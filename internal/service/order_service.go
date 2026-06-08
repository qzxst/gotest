package service

import (
	"errors"
	"time"

	"gotest/internal/logger"
	"gotest/internal/model"
	"gotest/internal/repository"
)

// OrderService 订单服务
type OrderService struct {
	repo     *repository.OrderRepository
	userRepo *repository.UserStatisticsRepository
}

// NewOrderService 创建订单服务实例
func NewOrderService() *OrderService {
	return &OrderService{
		repo:     repository.NewOrderRepository(),
		userRepo: repository.NewUserStatisticsRepository(),
	}
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(order *model.Order) error {
	// 检查订单是否已存在
	existingOrder := &model.Order{}
	if err := s.repo.GetByProviderOrderID(existingOrder, order.ProviderOrderID); err == nil && existingOrder.ID != "" {
		return errors.New("订单已存在")
	}

	// 设置默认值
	if order.CreateTime == 0 {
		order.CreateTime = time.Now().Unix()
	}
	if order.UpdateTime == 0 {
		order.UpdateTime = time.Now().Unix()
	}
	if order.Status == 0 {
		order.Status = model.OrderStatusWaiting
	}

	// 创建订单
	if err := s.repo.Create(order); err != nil {
		logger.Error("创建订单失败",
			logger.String("provider_order_id", order.ProviderOrderID),
			logger.Int("uid", order.UID),
			logger.LogError(err),
		)
		return err
	}

	logger.Info("创建订单成功",
		logger.String("id", order.ID),
		logger.String("provider_order_id", order.ProviderOrderID),
		logger.Int("uid", order.UID),
		logger.Int("price", order.Price),
	)

	return nil
}

// GetOrderByID 根据ID获取订单
func (s *OrderService) GetOrderByID(id string) (*model.Order, error) {
	order := &model.Order{}
	if err := s.repo.GetByID(order, id); err != nil {
		return nil, err
	}
	return order, nil
}

// GetOrderByProviderOrderID 根据提供商订单ID获取
func (s *OrderService) GetOrderByProviderOrderID(providerOrderID string) (*model.Order, error) {
	order := &model.Order{}
	if err := s.repo.GetByProviderOrderID(order, providerOrderID); err != nil {
		return nil, err
	}
	return order, nil
}

// UpdateOrder 更新订单
func (s *OrderService) UpdateOrder(order *model.Order) error {
	order.UpdateTime = time.Now().Unix()
	return s.repo.Update(order)
}

// UpdateOrderStatus 更新订单状态
func (s *OrderService) UpdateOrderStatus(id string, status int16) error {
	order, err := s.GetOrderByID(id)
	if err != nil {
		return err
	}

	// 状态验证
	if status < model.OrderStatusWaiting || status > model.OrderStatusRefunded {
		return errors.New("无效的订单状态")
	}

	// 更新状态
	err = s.repo.UpdateStatus(id, status, time.Now().Unix())
	if err != nil {
		logger.Error("更新订单状态失败",
			logger.String("order_id", id),
			logger.Int("status", int(status)),
			logger.LogError(err),
		)
		return err
	}

	logger.Info("更新订单状态成功",
		logger.String("order_id", id),
		logger.String("old_status", order.StatusText()),
		logger.String("new_status", (&model.Order{Status: status}).StatusText()),
	)

	return nil
}

// DeleteOrder 删除订单
func (s *OrderService) DeleteOrder(id string) error {
	return s.repo.Delete(id)
}

// ListOrders 分页查询订单列表
func (s *OrderService) ListOrders(page, pageSize int, where interface{}, args ...interface{}) ([]model.Order, int64, error) {
	var orders []model.Order
	total, err := s.repo.List(&orders, page, pageSize, where, args...)
	if err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

// ListOrdersByUID 根据用户ID查询订单列表
func (s *OrderService) ListOrdersByUID(uid int, page, pageSize int) ([]model.Order, int64, error) {
	return s.ListOrders(page, pageSize, "uid = ?", uid)
}

// ListOrdersByStatus 根据状态查询订单列表
func (s *OrderService) ListOrdersByStatus(status int, page, pageSize int) ([]model.Order, int64, error) {
	return s.ListOrders(page, pageSize, "status = ?", status)
}

// GetOrderStatistics 获取订单统计数据
func (s *OrderService) GetOrderStatistics() (map[string]interface{}, error) {
	statistics := make(map[string]interface{})

	// OrderStatusWaiting   int16 = 1 // 等待付款
	// OrderStatusSuccess   int16 = 2 // 发货成功
	// OrderStatusWaitCheck int16 = 3 // 延迟发货
	// OrderStatusFailed    int16 = 4 // 发货失败
	// OrderStatusRefunded  int16 = 5 // 玩家退单
	// 各状态订单数量
	waitingCount, _ := s.repo.CountByStatus(model.OrderStatusWaiting)
	completedCount, _ := s.repo.CountByStatus(model.OrderStatusSuccess)
	failedCount, _ := s.repo.CountByStatus(model.OrderStatusFailed)
	waitingCheckCount, _ := s.repo.CountByStatus(model.OrderStatusWaitCheck)
	refundedCount, _ := s.repo.CountByStatus(model.OrderStatusRefunded)

	statistics["waiting_count"] = waitingCount
	statistics["completed_count"] = completedCount
	statistics["failed_count"] = failedCount
	statistics["waiting_check_count"] = waitingCheckCount
	statistics["refunded_count"] = refundedCount

	// 总订单金额
	totalAmount, _ := s.repo.GetTotalAmount()
	statistics["total_amount"] = totalAmount

	return statistics, nil
}

// GetUserOrderInfo 获取用户订单信息
func (s *OrderService) GetUserOrderInfo(uid int) (map[string]interface{}, error) {
	info := make(map[string]interface{})

	// 订单数量
	orderCount, _ := s.repo.CountByUID(uid)
	info["order_count"] = orderCount

	// 是否首充
	hasOrder, _ := s.repo.HasOrderByUID(uid)
	info["is_charged"] = hasOrder

	// 首充时间
	if hasOrder {
		firstOrder, err := s.repo.GetFirstOrderByUID(uid)
		if err == nil {
			info["first_charge_time"] = firstOrder.CreateTime
		}
	}

	// 最近订单
	lastOrder, err := s.repo.GetLastOrderByUID(uid)
	if err == nil {
		info["last_order_time"] = lastOrder.CreateTime
		info["last_order_amount"] = lastOrder.Price
	}

	return info, nil
}

// PayOrder 支付订单
func (s *OrderService) PayOrder(id string) error {
	order, err := s.GetOrderByID(id)
	if err != nil {
		return err
	}

	// 只有待支付的订单可以支付
	if order.Status != model.OrderStatusWaiting {
		return errors.New("订单状态不允许支付")
	}

	// 更新为已支付
	err = s.UpdateOrderStatus(id, model.OrderStatusSuccess)
	if err != nil {
		return err
	}

	logger.Info("订单支付成功",
		logger.String("order_id", id),
		logger.Int("uid", order.UID),
		logger.Int("price", order.Price),
	)

	return nil
}

// CompleteOrder 完成订单
func (s *OrderService) CompleteOrder(id string) error {
	order, err := s.GetOrderByID(id)
	if err != nil {
		return err
	}

	if order.Status != model.OrderStatusWaiting {
		return errors.New("订单状态不允许完成")
	}

	// 更新为已完成
	err = s.UpdateOrderStatus(id, model.OrderStatusSuccess)
	if err != nil {
		return err
	}

	// 设置发放时间
	order.SendTime = time.Now().Unix()
	order.UpdateTime = time.Now().Unix()
	if err := s.repo.Update(order); err != nil {
		return err
	}

	logger.Info("订单完成",
		logger.String("order_id", id),
		logger.Int("uid", order.UID),
	)

	return nil
}

// RefundOrder 退款订单
func (s *OrderService) RefundOrder(id string) error {
	order, err := s.GetOrderByID(id)
	if err != nil {
		return err
	}

	// 只有已支付或已完成的订单可以退款
	if order.Status != model.OrderStatusSuccess {
		return errors.New("订单状态不允许退款")
	}

	// 更新为已退款
	err = s.UpdateOrderStatus(id, model.OrderStatusRefunded)
	if err != nil {
		return err
	}

	// 设置退款时间
	order.UpdateTime = time.Now().Unix()
	if err := s.repo.Update(order); err != nil {
		return err
	}

	logger.Info("订单退款",
		logger.String("order_id", id),
		logger.Int("uid", order.UID),
		logger.Int("price", order.Price),
	)

	return nil
}
