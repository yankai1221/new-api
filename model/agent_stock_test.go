package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/agent_setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupAgentStockTest(t *testing.T) (agentUserId int) {
	require.NoError(t, DB.AutoMigrate(&Agent{}, &AgentAllocationLog{}, &AgentPurchaseOrder{}, &AgentStockLog{}, &Redemption{}, &User{}))
	for _, tb := range []string{"agents", "redemptions", "agent_allocation_logs", "agent_purchase_orders", "agent_stock_logs"} {
		require.NoError(t, DB.Exec("DELETE FROM "+tb).Error)
	}
	require.NoError(t, DB.Exec("DELETE FROM users WHERE id BETWEEN 9100 AND 9199").Error)

	oldPrice, oldQPU := operation_setting.Price, common.QuotaPerUnit
	t.Cleanup(func() { operation_setting.Price, common.QuotaPerUnit = oldPrice, oldQPU })
	operation_setting.Price = 1
	common.QuotaPerUnit = 500000
	require.NoError(t, agent_setting.Apply(agent_setting.OptionPurchaseTiers,
		`[{"min_amount":500,"discount":0.9},{"min_amount":2000,"discount":0.8},{"min_amount":10000,"discount":0.6}]`))

	users := []User{
		{Id: 9101, Username: "agent_a", Password: "x", Status: 1, Group: "default", AffCode: "AF" + common.GetRandomString(6)},
		{Id: 9102, Username: "agent_b", Password: "x", Status: 1, Group: "default", AffCode: "AF" + common.GetRandomString(6)},
		{Id: 9111, Username: "cust_free", Password: "x", Status: 1, Group: "default", AffCode: "AF" + common.GetRandomString(6)},
		{Id: 9112, Username: "cust_of_b", Password: "x", Status: 1, Group: "default", AffCode: "AF" + common.GetRandomString(6), AgentId: 9102},
	}
	for i := range users {
		require.NoError(t, DB.Create(&users[i]).Error)
	}
	ca, cb := "STOCKAAA", "STOCKBBB"
	require.NoError(t, DB.Create(&Agent{UserId: 9101, Status: AgentStatusApproved, AgentCode: &ca}).Error)
	require.NoError(t, DB.Create(&Agent{UserId: 9102, Status: AgentStatusApproved, AgentCode: &cb}).Error)
	return 9101
}

func stockOf(t *testing.T, userId int) int64 {
	a, err := GetAgentByUserId(userId)
	require.NoError(t, err)
	return a.StockQuota
}

func TestAgentPurchaseFlow(t *testing.T) {
	agentId := setupAgentStockTest(t)

	_, err := CreateAgentPurchaseOrder(agentId, 499, "")
	assert.Error(t, err, "低于最低档应失败")

	order, err := CreateAgentPurchaseOrder(agentId, 2000, "微信转账")
	require.NoError(t, err)
	assert.Equal(t, 0.8, order.Discount)
	assert.Equal(t, int64(2500*500000), order.Quota)
	assert.Equal(t, int64(0), stockOf(t, agentId), "未确认收款前余额不变")

	_, err = ConfirmAgentPurchaseOrder(order.Id, 1, "已收款")
	require.NoError(t, err)
	assert.Equal(t, int64(2500*500000), stockOf(t, agentId))
	_, err = ConfirmAgentPurchaseOrder(order.Id, 1, "")
	assert.Error(t, err, "不能重复确认")
	assert.Equal(t, int64(2500*500000), stockOf(t, agentId))

	// 取消：代理只能取消自己的待付款订单
	o2, err := CreateAgentPurchaseOrder(agentId, 500, "")
	require.NoError(t, err)
	assert.Error(t, CancelAgentPurchaseOrder(o2.Id, 9102, 9102, ""), "不能取消别人的订单")
	require.NoError(t, CancelAgentPurchaseOrder(o2.Id, agentId, agentId, ""))
	_, err = ConfirmAgentPurchaseOrder(o2.Id, 1, "")
	assert.Error(t, err, "已取消的订单不能确认")

	// 管理员直接录入，指定 0.5 折扣应失败，0.7 成功
	_, err = AdminCreatePaidPurchase(agentId, 1, 1000, 0.5, "")
	assert.Error(t, err)
	_, err = AdminCreatePaidPurchase(agentId, 1, 700, 0.7, "活动价")
	require.NoError(t, err)
	assert.Equal(t, int64(3500*500000), stockOf(t, agentId))

	total, err := SumAgentPaidPurchase(agentId)
	require.NoError(t, err)
	assert.InDelta(t, 2700, total, 0.001)
}

func TestAgentGenerateVoidAndRedeem(t *testing.T) {
	agentId := setupAgentStockTest(t)
	_, err := AdminCreatePaidPurchase(agentId, 1, 500, 0, "")
	require.NoError(t, err)
	stock := stockOf(t, agentId) // 500/0.9 单位
	unit := 10 * 500000          // $10 面值

	// 余额不足整批失败，且不生成任何卡密
	_, err = AgentGenerateCodes(agentId, 1000/10, unit, "大批", 0)
	assert.Error(t, err)
	var cnt int64
	DB.Model(&Redemption{}).Where("agent_id = ?", agentId).Count(&cnt)
	assert.Equal(t, int64(0), cnt)
	assert.Equal(t, stock, stockOf(t, agentId))

	keys, err := AgentGenerateCodes(agentId, 3, unit, "10元卡", 0)
	require.NoError(t, err)
	require.Len(t, keys, 3)
	assert.Equal(t, stock-3*int64(unit), stockOf(t, agentId))

	// 无归属用户兑换 → 归属到该代理
	q, err := Redeem(keys[0], 9111, "1.2.3.4")
	require.NoError(t, err)
	assert.Equal(t, unit, q)
	u, _ := GetUserById(9111, true)
	assert.Equal(t, agentId, u.AgentId)

	// 充值日志带审计信息：支付方式、兑换 IP、卡密归属代理、本次绑定
	var topupLog Log
	require.NoError(t, LOG_DB.Where("user_id = ? AND type = ?", 9111, LogTypeTopup).Order("id desc").First(&topupLog).Error)
	assert.Equal(t, "1.2.3.4", topupLog.Ip)
	var other map[string]map[string]interface{}
	require.NoError(t, common.UnmarshalJsonStr(topupLog.Other, &other))
	info := other["admin_info"]
	agentUser, _ := GetUserById(agentId, false)
	assert.Equal(t, PaymentMethodRedemption, info["payment_method"])
	assert.Equal(t, "1.2.3.4", info["caller_ip"])
	assert.Equal(t, float64(agentId), info["agent_id"])
	assert.Equal(t, agentUser.Username, info["agent_username"])
	assert.Equal(t, true, info["agent_bound"])

	// 已归属其他代理的用户兑换 → 拒绝，卡密仍可用
	_, err = Redeem(keys[1], 9112, "")
	assert.ErrorIs(t, err, ErrRedeemAgentMismatch)
	var r Redemption
	require.NoError(t, DB.Where("`key` = ?", keys[1]).First(&r).Error)
	assert.Equal(t, common.RedemptionCodeStatusEnabled, r.Status)

	// 作废：已使用的不能作废；未使用的作废后退回余额
	var used, unused Redemption
	require.NoError(t, DB.Where("`key` = ?", keys[0]).First(&used).Error)
	require.NoError(t, DB.Where("`key` = ?", keys[2]).First(&unused).Error)
	invalid, _, err := AgentVoidCodes(agentId, []int{used.Id, unused.Id})
	require.NoError(t, err)
	assert.Equal(t, []int{used.Id}, invalid)
	invalid, refunded, err := AgentVoidCodes(agentId, []int{unused.Id})
	require.NoError(t, err)
	assert.Empty(t, invalid)
	assert.Equal(t, int64(unit), refunded)
	assert.Equal(t, stock-2*int64(unit), stockOf(t, agentId))
	// 别的代理不能作废
	invalid, _, err = AgentVoidCodes(9102, []int{r.Id})
	require.NoError(t, err)
	assert.Equal(t, []int{r.Id}, invalid)

	// 明细：进货 + 生成 + 作废，最后一条余额与当前一致
	logs, total, err := ListAgentStockLogs(agentId, 0, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Equal(t, stockOf(t, agentId), logs[0].Balance)

	// 管理员调整：扣减超过余额失败；必须填原因
	_, err = AdminAdjustAgentStock(agentId, 1, -stockOf(t, agentId)-1, "纠错")
	assert.Error(t, err)
	_, err = AdminAdjustAgentStock(agentId, 1, 100, "")
	assert.Error(t, err)
}

func TestDeleteAgent(t *testing.T) {
	agentId := setupAgentStockTest(t)
	_, err := AdminCreatePaidPurchase(agentId, 1, 500, 0, "")
	require.NoError(t, err)
	keys, err := AgentGenerateCodes(agentId, 2, 500000, "卡", 0)
	require.NoError(t, err)
	_, err = Redeem(keys[0], 9111, "") // 9111 归属到代理
	require.NoError(t, err)
	_, err = CreateAgentPurchaseOrder(agentId, 2000, "")
	require.NoError(t, err)

	a, _ := GetAgentByUserId(agentId)
	res, err := DeleteAgent(a.Id, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(1), res.DisabledCodes)
	assert.Equal(t, int64(1), res.UnboundUsers)
	assert.Equal(t, int64(1), res.CancelledOrder)

	a2, err := GetAgentByUserId(agentId)
	require.NoError(t, err)
	assert.Nil(t, a2, "代理记录已删除")
	u, _ := GetUserById(9111, true)
	assert.Equal(t, 0, u.AgentId)
	var r Redemption
	require.NoError(t, DB.Where("`key` = ?", keys[1]).First(&r).Error)
	assert.Equal(t, common.RedemptionCodeStatusDisabled, r.Status)
	// 删除后可以重新申请
	_, err = ApplyAgent(agentId, "wx", "重新申请")
	assert.NoError(t, err)
}

func TestRedeemPlainCodeTopupLog(t *testing.T) {
	setupAgentStockTest(t)
	code := Redemption{Key: "plain" + common.GetRandomString(27), Name: "普通卡", Quota: 500000, Status: common.RedemptionCodeStatusEnabled, CreatedTime: common.GetTimestamp()}
	require.NoError(t, DB.Create(&code).Error)

	_, err := Redeem(code.Key, 9111, "5.6.7.8")
	require.NoError(t, err)

	var topupLog Log
	require.NoError(t, LOG_DB.Where("user_id = ? AND type = ?", 9111, LogTypeTopup).Order("id desc").First(&topupLog).Error)
	var other map[string]map[string]interface{}
	require.NoError(t, common.UnmarshalJsonStr(topupLog.Other, &other))
	info := other["admin_info"]
	assert.Equal(t, PaymentMethodRedemption, info["payment_method"])
	assert.Equal(t, "5.6.7.8", info["caller_ip"])
	assert.Equal(t, float64(code.Id), info["redemption_id"])
	_, hasAgent := info["agent_username"]
	assert.False(t, hasAgent, "普通兑换码不应写归属代理")
}
