package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/agent_setting"

	"github.com/gin-gonic/gin"
)

// agentProgramInfo 代理政策（建站费、缴费说明、进货档位），用户侧和代理侧都会返回
func agentProgramInfo() gin.H {
	return gin.H{
		"fee_amount":          agent_setting.FeeAmount(),
		"payment_notice":      agent_setting.PaymentNotice(),
		"purchase_tiers":      agent_setting.Tiers(),
		"min_purchase_amount": agent_setting.MinPurchaseAmount(),
		"min_discount":        agent_setting.MinDiscount,
		"contact_qrcode":      agent_setting.ContactQrcode(),
		"contact_tip":         agent_setting.ContactTip(),
	}
}

func parsePositiveIntParam(c *gin.Context, name, msg string) (int, bool) {
	id, err := strconv.Atoi(c.Param(name))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, msg)
		return 0, false
	}
	return id, true
}

// ==================== 代理侧 ====================

// GetAgentPurchaseQuote 进货报价：按金额返回折扣与到账额度
func GetAgentPurchaseQuote(c *gin.Context) {
	amount, err := strconv.ParseFloat(strings.TrimSpace(c.Query("amount")), 64)
	if err != nil {
		common.ApiErrorMsg(c, "请输入进货金额")
		return
	}
	quote, err := model.QuotePurchase(amount, 0)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, quote)
}

type agentPurchaseRequest struct {
	Amount float64 `json:"amount"`
	Remark string  `json:"remark"`
}

// CreateAgentPurchase 代理提交进货订单（待付款）
func CreateAgentPurchase(c *gin.Context) {
	var req agentPurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	order, err := model.CreateAgentPurchaseOrder(c.GetInt("id"), req.Amount, req.Remark)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, order)
}

// ListAgentPurchases 代理查看自己的进货订单
func ListAgentPurchases(c *gin.Context) {
	status, _ := strconv.Atoi(c.Query("status"))
	pageInfo := common.GetPageQuery(c)
	orders, total, err := model.ListAgentPurchaseOrders(c.GetInt("id"), status, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(orders)
	common.ApiSuccess(c, pageInfo)
}

// CancelAgentPurchase 代理取消自己的待付款订单
func CancelAgentPurchase(c *gin.Context) {
	id, ok := parsePositiveIntParam(c, "id", "无效的订单 id")
	if !ok {
		return
	}
	userId := c.GetInt("id")
	if err := model.CancelAgentPurchaseOrder(id, userId, userId, ""); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, nil)
}

// ListAgentStockLogs 代理查看进货余额明细
func ListAgentStockLogs(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	logs, total, err := model.ListAgentStockLogs(c.GetInt("id"), pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(logs)
	common.ApiSuccess(c, pageInfo)
}

type agentGenerateCodesRequest struct {
	Count       int    `json:"count"`
	Quota       int    `json:"quota"` // 单张面值（额度）
	Name        string `json:"name"`
	ExpiredTime int64  `json:"expired_time"`
}

// AgentGenerateCodes 代理用进货余额生成卡密
func AgentGenerateCodes(c *gin.Context) {
	var req agentGenerateCodesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	keys, err := model.AgentGenerateCodes(c.GetInt("id"), req.Count, req.Quota, req.Name, req.ExpiredTime)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, gin.H{"count": len(keys), "keys": keys})
}

type agentVoidCodesRequest struct {
	RedemptionIds []int `json:"redemption_ids"`
}

// AgentVoidCodes 代理作废未使用卡密，面值退回进货余额
func AgentVoidCodes(c *gin.Context) {
	var req agentVoidCodesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	invalid, refunded, err := model.AgentVoidCodes(c.GetInt("id"), req.RedemptionIds)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	if len(invalid) > 0 {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "存在不能作废的卡密（需属于你且未使用）", "data": gin.H{"invalid_ids": invalid}})
		return
	}
	common.ApiSuccess(c, gin.H{"count": len(req.RedemptionIds), "refunded_quota": refunded})
}

// ==================== 管理员侧 ====================

type purchaseOrderWithAgent struct {
	*model.AgentPurchaseOrder
	AgentUsername string `json:"agent_username"`
}

// AdminListAgentPurchases 进货订单列表，可按状态、代理（user_id）筛选
func AdminListAgentPurchases(c *gin.Context) {
	status, _ := strconv.Atoi(c.Query("status"))
	agentUserId, _ := strconv.Atoi(c.Query("agent_user_id"))
	pageInfo := common.GetPageQuery(c)
	orders, total, err := model.ListAgentPurchaseOrders(agentUserId, status, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	ids := make([]int, 0, len(orders))
	seen := map[int]bool{}
	for _, o := range orders {
		if !seen[o.AgentId] {
			seen[o.AgentId] = true
			ids = append(ids, o.AgentId)
		}
	}
	names, err := model.GetUsernamesByIds(ids)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	items := make([]*purchaseOrderWithAgent, 0, len(orders))
	for _, o := range orders {
		items = append(items, &purchaseOrderWithAgent{AgentPurchaseOrder: o, AgentUsername: names[o.AgentId]})
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(items)
	common.ApiSuccess(c, pageInfo)
}

type adminPurchaseActionRequest struct {
	AdminRemark string `json:"admin_remark"`
}

// AdminConfirmAgentPurchase 确认收款，额度进入代理进货余额
func AdminConfirmAgentPurchase(c *gin.Context) {
	id, ok := parsePositiveIntParam(c, "id", "无效的订单 id")
	if !ok {
		return
	}
	var req adminPurchaseActionRequest
	_ = c.ShouldBindJSON(&req)
	order, err := model.ConfirmAgentPurchaseOrder(id, c.GetInt("id"), req.AdminRemark)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, order)
}

// AdminCancelAgentPurchase 取消待付款订单
func AdminCancelAgentPurchase(c *gin.Context) {
	id, ok := parsePositiveIntParam(c, "id", "无效的订单 id")
	if !ok {
		return
	}
	var req adminPurchaseActionRequest
	_ = c.ShouldBindJSON(&req)
	if err := model.CancelAgentPurchaseOrder(id, 0, c.GetInt("id"), req.AdminRemark); err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, nil)
}

type adminDirectPurchaseRequest struct {
	Amount      float64 `json:"amount"`
	Discount    float64 `json:"discount"` // 0 表示按档位
	AdminRemark string  `json:"admin_remark"`
}

// AdminDirectAgentPurchase 管理员直接录入一笔已收款进货
func AdminDirectAgentPurchase(c *gin.Context) {
	agent, ok := getApprovedAgentByRecordId(c)
	if !ok {
		return
	}
	var req adminDirectPurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	order, err := model.AdminCreatePaidPurchase(agent.UserId, c.GetInt("id"), req.Amount, req.Discount, req.AdminRemark)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, order)
}

type adminStockAdjustRequest struct {
	Change int64  `json:"change"` // 额度，正数增加，负数减少
	Remark string `json:"remark"`
}

// AdminAdjustAgentStock 手动调整进货余额
func AdminAdjustAgentStock(c *gin.Context) {
	id, ok := parseAgentIdParam(c)
	if !ok {
		return
	}
	agent, err := model.GetAgentById(id)
	if err != nil {
		common.ApiErrorMsg(c, "代理不存在")
		return
	}
	var req adminStockAdjustRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	balance, err := model.AdminAdjustAgentStock(agent.UserId, c.GetInt("id"), req.Change, req.Remark)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, gin.H{"stock_quota": balance})
}

// AdminGetAgentStockLogs 某代理的进货余额明细
func AdminGetAgentStockLogs(c *gin.Context) {
	id, ok := parseAgentIdParam(c)
	if !ok {
		return
	}
	agent, err := model.GetAgentById(id)
	if err != nil {
		common.ApiErrorMsg(c, "代理不存在")
		return
	}
	pageInfo := common.GetPageQuery(c)
	logs, total, err := model.ListAgentStockLogs(agent.UserId, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(logs)
	common.ApiSuccess(c, pageInfo)
}

// AdminDeleteAgent 删除代理（作废未使用卡密、解除客户归属、取消待付款订单）
func AdminDeleteAgent(c *gin.Context) {
	id, ok := parseAgentIdParam(c)
	if !ok {
		return
	}
	result, err := model.DeleteAgent(id, c.GetInt("id"))
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	common.ApiSuccess(c, result)
}
