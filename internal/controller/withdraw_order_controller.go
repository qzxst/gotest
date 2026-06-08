package controller

import (
	"strconv"
	"time"

	"gotest/internal/model"
	"gotest/internal/service"
	"gotest/internal/utils"

	"github.com/gin-gonic/gin"
)

// WithdrawOrderController 提现订单控制器
type WithdrawOrderController struct {
	Service *service.WithdrawOrderService
}

// NewWithdrawOrderController 创建提现订单控制器实例
func NewWithdrawOrderController(service *service.WithdrawOrderService) *WithdrawOrderController {
	return &WithdrawOrderController{
		Service: service,
	}
}

// GetOrder 获取订单详情
func (woc *WithdrawOrderController) GetOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithMessage("订单ID不能为空", c)
		return
	}

	order, err := woc.Service.GetOrderByID(id)
	if err != nil {
		utils.FailWithMessage("订单不存在", c)
		return
	}

	utils.OkWithData(order, c)
}

// CreateOrder 创建提现订单
func (woc *WithdrawOrderController) CreateOrder(c *gin.Context) {
	var order model.WithdrawOrder
	if err := c.ShouldBindJSON(&order); err != nil {
		utils.FailWithMessage(err.Error(), c)
		return
	}

	// 设置默认值
	if order.CreateTime == 0 {
		order.CreateTime = time.Now().Unix()
	}
	if order.UpdateTime == 0 {
		order.UpdateTime = time.Now().Unix()
	}

	err := woc.Service.CreateOrder(&order)
	if err != nil {
		utils.FailWithMessage("创建订单失败: "+err.Error(), c)
		return
	}

	utils.OkDetailed(order, "订单创建成功", c)
}

// UpdateOrder 更新订单
func (woc *WithdrawOrderController) UpdateOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithMessage("订单ID不能为空", c)
		return
	}

	var order model.WithdrawOrder
	if err := c.ShouldBindJSON(&order); err != nil {
		utils.FailWithMessage(err.Error(), c)
		return
	}

	order.ID = id
	err := woc.Service.UpdateOrder(&order)
	if err != nil {
		utils.FailWithMessage("更新订单失败: "+err.Error(), c)
		return
	}

	utils.OkWithMessage("订单更新成功", c)
}

// UpdateOrderStatus 更新订单状态
func (woc *WithdrawOrderController) UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithMessage("订单ID不能为空", c)
		return
	}

	var req struct {
		Status int `json:"status" binding:"required"`
		MgrID  int `json:"mgr_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailWithMessage(err.Error(), c)
		return
	}

	err := woc.Service.UpdateOrderStatus(id, req.Status, req.MgrID)
	if err != nil {
		utils.FailWithMessage("更新状态失败: "+err.Error(), c)
		return
	}

	utils.OkWithMessage("状态更新成功", c)
}

// DeleteOrder 删除订单
func (woc *WithdrawOrderController) DeleteOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithMessage("订单ID不能为空", c)
		return
	}

	err := woc.Service.DeleteOrder(id)
	if err != nil {
		utils.FailWithMessage("删除订单失败: "+err.Error(), c)
		return
	}

	utils.OkWithMessage("订单删除成功", c)
}

// ListOrders 获取订单列表
func (woc *WithdrawOrderController) ListOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	uid := c.Query("uid")
	status := c.Query("status")

	var orders []model.WithdrawOrder
	var total int64
	var err error

	if uid != "" {
		uidInt, _ := strconv.Atoi(uid)
		orders, total, err = woc.Service.ListOrdersByUID(uidInt, page, pageSize)
	} else if status != "" {
		statusInt, _ := strconv.Atoi(status)
		orders, total, err = woc.Service.ListOrdersByStatus(statusInt, page, pageSize)
	} else {
		orders, total, err = woc.Service.ListOrders(page, pageSize, nil)
	}

	if err != nil {
		utils.FailWithMessage("获取订单列表失败: "+err.Error(), c)
		return
	}

	utils.OkDetailed(gin.H{
		"list":  orders,
		"total": total,
		"page":  page,
		"size":  pageSize,
	}, "订单列表获取成功", c)
}

// GetStatistics 获取订单统计
func (woc *WithdrawOrderController) GetStatistics(c *gin.Context) {
	stats, err := woc.Service.GetOrderStatistics()
	if err != nil {
		utils.FailWithMessage("获取统计数据失败: "+err.Error(), c)
		return
	}

	utils.OkWithData(stats, c)
}

// ProcessOrder 处理订单（发放）
func (woc *WithdrawOrderController) ProcessOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithMessage("订单ID不能为空", c)
		return
	}

	var req struct {
		MgrID int `json:"mgr_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailWithMessage(err.Error(), c)
		return
	}

	err := woc.Service.ProcessOrder(id, req.MgrID)
	if err != nil {
		utils.FailWithMessage("处理订单失败: "+err.Error(), c)
		return
	}

	utils.OkWithMessage("订单处理成功", c)
}

// BatchProcessOrders 批量处理订单
func (woc *WithdrawOrderController) BatchProcessOrders(c *gin.Context) {
	var req struct {
		OrderIDs []string `json:"order_ids" binding:"required"`
		MgrID    int      `json:"mgr_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailWithMessage(err.Error(), c)
		return
	}

	successCount, failCount, err := woc.Service.BatchProcessOrders(req.OrderIDs, req.MgrID)
	if err != nil {
		utils.FailWithMessage("批量处理失败: "+err.Error(), c)
		return
	}

	utils.OkDetailed(gin.H{
		"success_count": successCount,
		"fail_count":    failCount,
	}, "批量处理完成", c)
}
