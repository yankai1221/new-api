package model

import (
	"errors"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/setting/agent_setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"gorm.io/gorm"
)

// ==================== 进货订单 ====================

// 进货订单状态
const (
	AgentPurchaseStatusPending   = 1 // 待付款（代理已提交，等管理员确认收款）
	AgentPurchaseStatusPaid      = 2 // 已确认收款，额度已入进货余额
	AgentPurchaseStatusCancelled = 3 // 已取消
)

// AgentPurchaseOrder 代理进货订单。金额单位：元。折扣与到账额度在下单时按当时的档位计算并保存。
type AgentPurchaseOrder struct {
	Id          int     `json:"id"`
	AgentId     int     `json:"agent_id" gorm:"index"` // 代理的 user_id
	Amount      float64 `json:"amount"`                // 进货金额（元）
	Discount    float64 `json:"discount"`              // 折扣，0.8 表示 8 折
	Quota       int64   `json:"quota" gorm:"bigint"`   // 到账额度
	Status      int     `json:"status" gorm:"type:int;default:1;index"`
	Remark      string  `json:"remark" gorm:"type:varchar(255)"`       // 代理备注（如付款方式/流水号）
	AdminRemark string  `json:"admin_remark" gorm:"type:varchar(255)"` // 管理员备注
	OperatorId  int     `json:"operator_id"`                           // 确认/取消的管理员
	CreatedTime int64   `json:"created_time" gorm:"bigint"`
	PaidTime    int64   `json:"paid_time" gorm:"bigint"`
}

// ==================== 进货余额明细 ====================

// 余额变动类型
const (
	AgentStockLogPurchase = 1 // 进货入账
	AgentStockLogGenerate = 2 // 生成卡密扣除
	AgentStockLogVoid     = 3 // 作废卡密退回
	AgentStockLogAdjust   = 4 // 管理员调整
)

// AgentStockLog 进货余额变动明细，用于对账
type AgentStockLog struct {
	Id          int    `json:"id"`
	AgentId     int    `json:"agent_id" gorm:"index"` // 代理的 user_id
	Type        int    `json:"type"`
	Change      int64  `json:"change" gorm:"bigint"`  // 变动额度，正数增加，负数减少
	Balance     int64  `json:"balance" gorm:"bigint"` // 变动后余额
	RefId       int    `json:"ref_id"`                // 关联的进货订单 id
	OperatorId  int    `json:"operator_id"`           // 操作人（代理本人或管理员）
	Remark      string `json:"remark" gorm:"type:varchar(255)"`
	CreatedTime int64  `json:"created_time" gorm:"bigint"`
}

// changeAgentStock 在事务内变动进货余额并写明细。扣减时余额不足返回错误。
func changeAgentStock(tx *gorm.DB, agentUserId int, change int64, logType, refId, operatorId int, remark string) (int64, error) {
	if change == 0 {
		return 0, errors.New("变动额度不能为 0")
	}
	q := tx.Model(&Agent{}).Where("user_id = ?", agentUserId)
	if change < 0 {
		q = q.Where("stock_quota >= ?", -change)
	}
	res := q.Update("stock_quota", gorm.Expr("stock_quota + ?", change))
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected != 1 {
		if change < 0 {
			return 0, errors.New("进货余额不足")
		}
		return 0, errors.New("代理不存在")
	}
	var agent Agent
	if err := tx.Select("stock_quota").Where("user_id = ?", agentUserId).First(&agent).Error; err != nil {
		return 0, err
	}
	log := &AgentStockLog{
		AgentId:     agentUserId,
		Type:        logType,
		Change:      change,
		Balance:     agent.StockQuota,
		RefId:       refId,
		OperatorId:  operatorId,
		Remark:      remark,
		CreatedTime: common.GetTimestamp(),
	}
	if err := tx.Create(log).Error; err != nil {
		return 0, err
	}
	return agent.StockQuota, nil
}

// PurchaseQuote 进货报价：按金额匹配档位，算出折扣和到账额度
type PurchaseQuote struct {
	Amount   float64 `json:"amount"`
	Discount float64 `json:"discount"`
	Quota    int64   `json:"quota"`
}

// QuotePurchase 按档位计算；discountOverride>0 时使用管理员指定的折扣（仍需 >= 6 折）
func QuotePurchase(amount float64, discountOverride float64) (*PurchaseQuote, error) {
	if amount <= 0 {
		return nil, errors.New("进货金额必须大于 0")
	}
	if amount > 10000000 {
		return nil, errors.New("进货金额过大")
	}
	discount := discountOverride
	if discount <= 0 {
		d, ok := agent_setting.ResolveDiscount(amount)
		if !ok {
			return nil, fmt.Errorf("单笔进货金额不能低于 %g 元", agent_setting.MinPurchaseAmount())
		}
		discount = d
	}
	quota, err := agent_setting.QuotaForPurchase(amount, discount, operation_setting.Price, common.QuotaPerUnit)
	if err != nil {
		return nil, err
	}
	return &PurchaseQuote{Amount: amount, Discount: discount, Quota: quota}, nil
}

// roundMoney 金额保留两位小数
func roundMoney(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}

// CreateAgentPurchaseOrder 代理提交进货订单（待付款）。同一代理最多 5 笔待付款订单。
func CreateAgentPurchaseOrder(agentUserId int, amount float64, remark string) (*AgentPurchaseOrder, error) {
	amount = roundMoney(amount)
	quote, err := QuotePurchase(amount, 0)
	if err != nil {
		return nil, err
	}
	var pending int64
	if err := DB.Model(&AgentPurchaseOrder{}).
		Where("agent_id = ? AND status = ?", agentUserId, AgentPurchaseStatusPending).
		Count(&pending).Error; err != nil {
		return nil, err
	}
	if pending >= 5 {
		return nil, errors.New("待付款的进货订单过多，请先付款或取消已有订单")
	}
	order := &AgentPurchaseOrder{
		AgentId:     agentUserId,
		Amount:      quote.Amount,
		Discount:    quote.Discount,
		Quota:       quote.Quota,
		Status:      AgentPurchaseStatusPending,
		Remark:      truncateRunes(strings.TrimSpace(remark), 255),
		CreatedTime: common.GetTimestamp(),
	}
	if err := DB.Create(order).Error; err != nil {
		return nil, err
	}
	return order, nil
}

// ConfirmAgentPurchaseOrder 管理员确认收款：订单置为已付款并把额度加入进货余额（事务，防重复确认）
func ConfirmAgentPurchaseOrder(orderId, operatorId int, adminRemark string) (*AgentPurchaseOrder, error) {
	var order AgentPurchaseOrder
	err := DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&order, "id = ?", orderId).Error; err != nil {
			return errors.New("进货订单不存在")
		}
		if order.Status != AgentPurchaseStatusPending {
			return errors.New("只能确认「待付款」的订单")
		}
		now := common.GetTimestamp()
		res := tx.Model(&AgentPurchaseOrder{}).
			Where("id = ? AND status = ?", orderId, AgentPurchaseStatusPending).
			Updates(map[string]interface{}{
				"status":       AgentPurchaseStatusPaid,
				"operator_id":  operatorId,
				"admin_remark": truncateRunes(strings.TrimSpace(adminRemark), 255),
				"paid_time":    now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return errors.New("订单状态已变化，请刷新后重试")
		}
		remark := fmt.Sprintf("进货 %.2f 元，%s折", order.Amount, discountText(order.Discount))
		_, err := changeAgentStock(tx, order.AgentId, order.Quota, AgentStockLogPurchase, order.Id, operatorId, remark)
		return err
	})
	if err != nil {
		return nil, err
	}
	return GetAgentPurchaseOrder(orderId)
}

// CancelAgentPurchaseOrder 取消待付款订单。agentUserId>0 时只能取消自己的订单（代理侧）。
func CancelAgentPurchaseOrder(orderId, agentUserId, operatorId int, adminRemark string) error {
	q := DB.Model(&AgentPurchaseOrder{}).Where("id = ? AND status = ?", orderId, AgentPurchaseStatusPending)
	if agentUserId > 0 {
		q = q.Where("agent_id = ?", agentUserId)
	}
	updates := map[string]interface{}{
		"status":      AgentPurchaseStatusCancelled,
		"operator_id": operatorId,
	}
	if adminRemark != "" {
		updates["admin_remark"] = truncateRunes(strings.TrimSpace(adminRemark), 255)
	}
	res := q.Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return errors.New("订单不存在或不是「待付款」状态")
	}
	return nil
}

// AdminCreatePaidPurchase 管理员直接录入一笔已收款的进货（可指定折扣），立即入账
func AdminCreatePaidPurchase(agentUserId, operatorId int, amount, discountOverride float64, adminRemark string) (*AgentPurchaseOrder, error) {
	amount = roundMoney(amount)
	quote, err := QuotePurchase(amount, discountOverride)
	if err != nil {
		return nil, err
	}
	now := common.GetTimestamp()
	order := &AgentPurchaseOrder{
		AgentId:     agentUserId,
		Amount:      quote.Amount,
		Discount:    quote.Discount,
		Quota:       quote.Quota,
		Status:      AgentPurchaseStatusPaid,
		AdminRemark: truncateRunes(strings.TrimSpace(adminRemark), 255),
		OperatorId:  operatorId,
		CreatedTime: now,
		PaidTime:    now,
	}
	err = DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		remark := fmt.Sprintf("管理员录入进货 %.2f 元，%s折", order.Amount, discountText(order.Discount))
		_, err := changeAgentStock(tx, agentUserId, order.Quota, AgentStockLogPurchase, order.Id, operatorId, remark)
		return err
	})
	if err != nil {
		return nil, err
	}
	return order, nil
}

// AdminAdjustAgentStock 管理员手动调整进货余额（纠错用），必须填写原因
func AdminAdjustAgentStock(agentUserId, operatorId int, change int64, remark string) (int64, error) {
	remark = strings.TrimSpace(remark)
	if remark == "" {
		return 0, errors.New("请填写调整原因")
	}
	var balance int64
	err := DB.Transaction(func(tx *gorm.DB) error {
		var err error
		balance, err = changeAgentStock(tx, agentUserId, change, AgentStockLogAdjust, 0, operatorId, truncateRunes(remark, 255))
		return err
	})
	return balance, err
}

func GetAgentPurchaseOrder(id int) (*AgentPurchaseOrder, error) {
	var order AgentPurchaseOrder
	err := DB.First(&order, "id = ?", id).Error
	return &order, err
}

// ListAgentPurchaseOrders 进货订单列表。agentUserId>0 只看该代理；status=0 不过滤
func ListAgentPurchaseOrders(agentUserId, status, startIdx, num int) ([]*AgentPurchaseOrder, int64, error) {
	q := DB.Model(&AgentPurchaseOrder{})
	if agentUserId > 0 {
		q = q.Where("agent_id = ?", agentUserId)
	}
	if status > 0 {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var orders []*AgentPurchaseOrder
	err := q.Order("id desc").Limit(num).Offset(startIdx).Find(&orders).Error
	return orders, total, err
}

// ListAgentStockLogs 进货余额明细
func ListAgentStockLogs(agentUserId, startIdx, num int) ([]*AgentStockLog, int64, error) {
	q := DB.Model(&AgentStockLog{}).Where("agent_id = ?", agentUserId)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var logs []*AgentStockLog
	err := q.Order("id desc").Limit(num).Offset(startIdx).Find(&logs).Error
	return logs, total, err
}

// SumAgentPaidPurchase 累计已付款进货金额
func SumAgentPaidPurchase(agentUserId int) (float64, error) {
	var total float64
	err := DB.Model(&AgentPurchaseOrder{}).
		Where("agent_id = ? AND status = ?", agentUserId, AgentPurchaseStatusPaid).
		Select("COALESCE(SUM(amount),0)").Scan(&total).Error
	return total, err
}

// ==================== 代理自助生成 / 作废卡密 ====================

// AgentGenerateCodes 代理用进货余额生成卡密：先扣余额（余额不足整批失败），再生成卡密
func AgentGenerateCodes(agentUserId, count, quotaPerCode int, name string, expiredTime int64) ([]string, error) {
	if count <= 0 {
		return nil, errors.New("数量必须大于 0")
	}
	if count > 500 {
		return nil, errors.New("单次生成数量不能超过 500")
	}
	if quotaPerCode <= 0 {
		return nil, errors.New("卡密面值必须大于 0")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("请填写卡密名称")
	}
	name = truncateRunes(name, 20)
	now := common.GetTimestamp()
	if expiredTime != 0 && expiredTime < now {
		return nil, errors.New("过期时间不能早于现在")
	}
	total := int64(count) * int64(quotaPerCode)
	var keys []string
	err := DB.Transaction(func(tx *gorm.DB) error {
		remark := fmt.Sprintf("生成卡密 %d 张，面值 %s", count, logger.LogQuota(quotaPerCode))
		if _, err := changeAgentStock(tx, agentUserId, -total, AgentStockLogGenerate, 0, agentUserId, remark); err != nil {
			return err
		}
		for i := 0; i < count; i++ {
			key := common.GetUUID()
			r := &Redemption{
				UserId:        agentUserId,
				Name:          name,
				Key:           key,
				Status:        common.RedemptionCodeStatusEnabled,
				Quota:         quotaPerCode,
				CreatedTime:   now,
				ExpiredTime:   expiredTime,
				AgentId:       agentUserId,
				AllocatedTime: now,
			}
			if err := tx.Create(r).Error; err != nil {
				return err
			}
			keys = append(keys, key)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return keys, nil
}

// AgentVoidCodes 代理作废自己名下未使用的卡密，面值退回进货余额（整批，任一不合格则失败）
func AgentVoidCodes(agentUserId int, ids []int) (invalid []int, refunded int64, err error) {
	if len(ids) == 0 {
		return nil, 0, errors.New("未选择卡密")
	}
	if len(ids) > 500 {
		return nil, 0, errors.New("单次最多作废 500 张")
	}
	var reds []*Redemption
	if err = DB.Where("id IN ?", ids).Find(&reds).Error; err != nil {
		return nil, 0, err
	}
	found := make(map[int]*Redemption, len(reds))
	for _, r := range reds {
		found[r.Id] = r
	}
	var total int64
	for _, id := range ids {
		r, ok := found[id]
		if !ok || r.AgentId != agentUserId || r.Status != common.RedemptionCodeStatusEnabled {
			invalid = append(invalid, id)
			continue
		}
		total += int64(r.Quota)
	}
	if len(invalid) > 0 {
		return invalid, 0, nil
	}
	err = DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&Redemption{}).
			Where("id IN ? AND agent_id = ? AND status = ?", ids, agentUserId, common.RedemptionCodeStatusEnabled).
			Update("status", common.RedemptionCodeStatusDisabled)
		if res.Error != nil {
			return res.Error
		}
		if int(res.RowsAffected) != len(ids) {
			return errors.New("部分卡密状态已变化，请刷新后重试")
		}
		remark := fmt.Sprintf("作废卡密 %d 张退回", len(ids))
		_, err := changeAgentStock(tx, agentUserId, total, AgentStockLogVoid, 0, agentUserId, remark)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return nil, total, nil
}

// ==================== 删除代理 ====================

// DeleteAgentResult 删除代理的影响统计
type DeleteAgentResult struct {
	DisabledCodes  int64 `json:"disabled_codes"`  // 作废的未使用卡密数
	UnboundUsers   int64 `json:"unbound_users"`   // 解除归属的客户数
	CancelledOrder int64 `json:"cancelled_order"` // 取消的待付款订单数
	LostStockQuota int64 `json:"lost_stock_quota"`
}

// DeleteAgent 删除代理：作废其名下未使用卡密、解除客户归属、取消待付款进货订单、删除代理记录。
// 进货订单、余额明细、卡密记录保留用于对账。删除后该用户可重新申请。
func DeleteAgent(id, operatorId int) (*DeleteAgentResult, error) {
	agent, err := GetAgentById(id)
	if err != nil {
		return nil, errors.New("代理不存在")
	}
	result := &DeleteAgentResult{LostStockQuota: agent.StockQuota}
	err = DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&Redemption{}).
			Where("agent_id = ? AND status = ?", agent.UserId, common.RedemptionCodeStatusEnabled).
			Update("status", common.RedemptionCodeStatusDisabled)
		if res.Error != nil {
			return res.Error
		}
		result.DisabledCodes = res.RowsAffected
		res = tx.Model(&User{}).Where("agent_id = ?", agent.UserId).Update("agent_id", 0)
		if res.Error != nil {
			return res.Error
		}
		result.UnboundUsers = res.RowsAffected
		res = tx.Model(&AgentPurchaseOrder{}).
			Where("agent_id = ? AND status = ?", agent.UserId, AgentPurchaseStatusPending).
			Updates(map[string]interface{}{"status": AgentPurchaseStatusCancelled, "operator_id": operatorId, "admin_remark": "删除代理时取消"})
		if res.Error != nil {
			return res.Error
		}
		result.CancelledOrder = res.RowsAffected
		if agent.StockQuota != 0 {
			log := &AgentStockLog{
				AgentId:     agent.UserId,
				Type:        AgentStockLogAdjust,
				Change:      -agent.StockQuota,
				Balance:     0,
				OperatorId:  operatorId,
				Remark:      "删除代理，进货余额清零",
				CreatedTime: common.GetTimestamp(),
			}
			if err := tx.Create(log).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&Agent{}, "id = ?", agent.Id).Error
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ==================== 工具 ====================

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// discountText 0.85 -> "8.5"，0.8 -> "8"
func discountText(d float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", d*10), "0"), ".")
}
