package controller

import (
	"strconv"
	"time"

	"gotest/internal/model"
	"gotest/internal/service"
	"gotest/internal/utils"

	"github.com/gin-gonic/gin"
)

// OrderController 订单控制器
type OrderController struct {
	Controller
	Service *service.OrderService
}

// NewOrderController 创建订单控制器实例
func NewOrderController(service *service.OrderService) *OrderController {
	return &OrderController{
		Service: service,
	}
}

// GetOrder 获取订单详情
func (oc *OrderController) GetOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithCodeAndMessage(400, "订单ID不能为空", c)
		return
	}

	order, err := oc.Service.GetOrderByID(id)
	if err != nil {
		utils.FailWithCodeAndMessage(404, "订单不存在", c)
		return
	}

	utils.OkWithData(order, c)
}

// CreateOrder 创建订单
func (oc *OrderController) CreateOrder(c *gin.Context) {
	var order model.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		utils.FailWithCodeAndMessage(400, err.Error(), c)
		return
	}

	// 设置默认值
	if order.CreateTime == 0 {
		order.CreateTime = time.Now().Unix()
	}
	if order.UpdateTime == 0 {
		order.UpdateTime = time.Now().Unix()
	}

	err := oc.Service.CreateOrder(&order)
	if err != nil {
		utils.FailWithCodeAndMessage(500, "创建订单失败: "+err.Error(), c)
		return
	}

	utils.OkDetailed(order, "订单创建成功", c)
}

// UpdateOrder 更新订单
func (oc *OrderController) UpdateOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithCodeAndMessage(400, "订单ID不能为空", c)
		return
	}

	var order model.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		utils.FailWithCodeAndMessage(400, err.Error(), c)
		return
	}

	order.ID = id
	err := oc.Service.UpdateOrder(&order)
	if err != nil {
		utils.FailWithCodeAndMessage(500, "更新订单失败: "+err.Error(), c)
		return
	}

	utils.OkWithMessage("订单更新成功", c)
}

// UpdateOrderStatus 更新订单状态
func (oc *OrderController) UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithCodeAndMessage(400, "订单ID不能为空", c)
		return
	}

	var req struct {
		Status int16 `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.FailWithCodeAndMessage(400, err.Error(), c)
		return
	}

	err := oc.Service.UpdateOrderStatus(id, req.Status)
	if err != nil {
		utils.FailWithCodeAndMessage(500, "更新状态失败: "+err.Error(), c)
		return
	}

	utils.OkWithMessage("状态更新成功", c)
}

// DeleteOrder 删除订单
func (oc *OrderController) DeleteOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithCodeAndMessage(400, "订单ID不能为空", c)
		return
	}

	err := oc.Service.DeleteOrder(id)
	if err != nil {
		utils.FailWithCodeAndMessage(500, "删除订单失败: "+err.Error(), c)
		return
	}

	utils.OkWithMessage("订单删除成功", c)
}

// ListOrders 获取订单列表
func (oc *OrderController) ListOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	uid := c.Query("uid")
	status := c.Query("status")

	var orders []model.Order
	var total int64
	var err error

	if uid != "" {
		uidInt, _ := strconv.Atoi(uid)
		orders, total, err = oc.Service.ListOrdersByUID(uidInt, page, pageSize)
	} else if status != "" {
		statusInt, _ := strconv.Atoi(status)
		orders, total, err = oc.Service.ListOrdersByStatus(statusInt, page, pageSize)
	} else {
		orders, total, err = oc.Service.ListOrders(page, pageSize, nil)
	}

	if err != nil {
		utils.FailWithCodeAndMessage(500, "获取订单列表失败: "+err.Error(), c)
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
func (oc *OrderController) GetStatistics(c *gin.Context) {
	stats, err := oc.Service.GetOrderStatistics()
	if err != nil {
		utils.FailWithCodeAndMessage(500, "获取统计数据失败: "+err.Error(), c)
		return
	}

	utils.OkWithData(stats, c)
}

// GetUserOrderInfo 获取用户订单信息
func (oc *OrderController) GetUserOrderInfo(c *gin.Context) {
	uid := c.Param("uid")
	if uid == "" {
		utils.FailWithCodeAndMessage(400, "用户ID不能为空", c)
		return
	}

	uidInt, _ := strconv.Atoi(uid)
	info, err := oc.Service.GetUserOrderInfo(uidInt)
	if err != nil {
		utils.FailWithCodeAndMessage(500, "获取用户订单信息失败: "+err.Error(), c)
		return
	}

	utils.OkWithData(info, c)
}

// PayOrder 支付订单
func (oc *OrderController) PayOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithCodeAndMessage(400, "订单ID不能为空", c)
		return
	}

	err := oc.Service.PayOrder(id)
	if err != nil {
		utils.FailWithCodeAndMessage(500, "支付失败: "+err.Error(), c)
		return
	}

	utils.OkWithData("订单支付成功", c)
}

// CompleteOrder 完成订单
func (oc *OrderController) CompleteOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithCodeAndMessage(400, "订单ID不能为空", c)
		return
	}

	err := oc.Service.CompleteOrder(id)
	if err != nil {
		utils.FailWithCodeAndMessage(500, "完成订单失败: "+err.Error(), c)
		return
	}

	utils.OkWithData("订单已完成", c)
}

// RefundOrder 退款订单
func (oc *OrderController) RefundOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.FailWithCodeAndMessage(400, "订单ID不能为空", c)
		return
	}

	err := oc.Service.RefundOrder(id)
	if err != nil {
		utils.FailWithCodeAndMessage(500, "退款失败: "+err.Error(), c)
		return
	}

	utils.OkWithData("订单已退款", c)
}
