package service

import (
	"errors"
	"time"

	"gotest/internal/logger"
	"gotest/internal/model"
	"gotest/internal/repository"
)

// WithdrawOrderService 提现订单服务
type WithdrawOrderService struct {
	repo *repository.WithdrawOrderRepository
}

// NewWithdrawOrderService 创建提现订单服务实例
func NewWithdrawOrderService() *WithdrawOrderService {
	return &WithdrawOrderService{
		repo: repository.NewWithdrawOrderRepository(),
	}
}

// CreateOrder 创建提现订单
func (s *WithdrawOrderService) CreateOrder(order *model.WithdrawOrder) error {
	// 检查订单是否已存在
	existingOrder := &model.WithdrawOrder{}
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
	if order.IsSendOk == 0 {
		order.IsSendOk = model.SendStatusPending
	}

	// 创建订单
	if err := s.repo.Create(order); err != nil {
		logger.Error("创建提现订单失败",
			logger.String("provider_order_id", order.ProviderOrderID),
			logger.Int("uid", order.UID),
			logger.LogError(err),
		)
		return err
	}

	logger.Info("创建提现订单成功",
		logger.String("id", order.ID),
		logger.String("provider_order_id", order.ProviderOrderID),
		logger.Int("uid", order.UID),
	)

	return nil
}

// GetOrderByID 根据ID获取订单
func (s *WithdrawOrderService) GetOrderByID(id string) (*model.WithdrawOrder, error) {
	order := &model.WithdrawOrder{}
	if err := s.repo.GetByID(order, id); err != nil {
		return nil, err
	}
	return order, nil
}

// GetOrderByProviderOrderID 根据提供商订单ID获取
func (s *WithdrawOrderService) GetOrderByProviderOrderID(providerOrderID string) (*model.WithdrawOrder, error) {
	order := &model.WithdrawOrder{}
	if err := s.repo.GetByProviderOrderID(order, providerOrderID); err != nil {
		return nil, err
	}
	return order, nil
}

// UpdateOrder 更新订单
func (s *WithdrawOrderService) UpdateOrder(order *model.WithdrawOrder) error {
	order.UpdateTime = time.Now().Unix()
	return s.repo.Update(order)
}

// UpdateOrderStatus 更新订单状态
func (s *WithdrawOrderService) UpdateOrderStatus(id string, status int, mgrID int) error {
	order, err := s.GetOrderByID(id)
	if err != nil {
		return err
	}

	// 状态验证
	if status < model.SendStatusPending || status > model.SendStatusVirtual {
		return errors.New("无效的订单状态")
	}

	// 更新状态
	err = s.repo.UpdateStatus(id, status, mgrID, time.Now().Unix())
	if err != nil {
		logger.Error("更新提现订单状态失败",
			logger.String("order_id", id),
			logger.Int("status", status),
			logger.LogError(err),
		)
		return err
	}

	logger.Info("更新提现订单状态成功",
		logger.String("order_id", id),
		logger.String("old_status", order.IsSendOkText()),
		logger.String("new_status", (&model.WithdrawOrder{IsSendOk: status}).IsSendOkText()),
		logger.Int("mgr_id", mgrID),
	)

	return nil
}

// DeleteOrder 删除订单
func (s *WithdrawOrderService) DeleteOrder(id string) error {
	return s.repo.Delete(id)
}

// ListOrders 分页查询订单列表
func (s *WithdrawOrderService) ListOrders(page, pageSize int, where interface{}, args ...interface{}) ([]model.WithdrawOrder, int64, error) {
	var orders []model.WithdrawOrder
	total, err := s.repo.List(&orders, page, pageSize, where, args...)
	if err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

// ListOrdersByUID 根据用户ID查询订单列表
func (s *WithdrawOrderService) ListOrdersByUID(uid int, page, pageSize int) ([]model.WithdrawOrder, int64, error) {
	return s.ListOrders(page, pageSize, "uid = ?", uid)
}

// ListOrdersByStatus 根据状态查询订单列表
func (s *WithdrawOrderService) ListOrdersByStatus(status int, page, pageSize int) ([]model.WithdrawOrder, int64, error) {
	return s.ListOrders(page, pageSize, "isSendOk = ?", status)
}

// GetOrderStatistics 获取订单统计数据
func (s *WithdrawOrderService) GetOrderStatistics() (map[string]interface{}, error) {
	statistics := make(map[string]interface{})

	// 各状态订单数量
	pendingCount, _ := s.repo.CountByStatus(model.SendStatusPending)
	sendingCount, _ := s.repo.CountByStatus(model.SendStatusSending)
	successCount, _ := s.repo.CountByStatus(model.SendStatusSuccess)
	failedCount, _ := s.repo.CountByStatus(model.SendStatusFailed)
	refundCount, _ := s.repo.CountByStatus(model.SendStatusRefund)

	statistics["pending_count"] = pendingCount
	statistics["sending_count"] = sendingCount
	statistics["success_count"] = successCount
	statistics["failed_count"] = failedCount
	statistics["refund_count"] = refundCount

	// 总提现金额
	totalAmount, _ := s.repo.GetTotalAmount()
	statistics["total_amount"] = totalAmount

	return statistics, nil
}

// ProcessOrder 处理订单（发放）
func (s *WithdrawOrderService) ProcessOrder(id string, mgrID int) error {
	order, err := s.GetOrderByID(id)
	if err != nil {
		return err
	}

	// 只有待发放和发放失败的订单可以处理
	if order.IsSendOk != model.SendStatusPending && order.IsSendOk != model.SendStatusFailed {
		return errors.New("当前状态不允许此操作")
	}

	// 更新为正在发放
	err = s.UpdateOrderStatus(id, model.SendStatusSending, mgrID)
	if err != nil {
		return err
	}

	// 更新为发放成功
	err = s.UpdateOrderStatus(id, model.SendStatusSuccess, mgrID)
	if err != nil {
		return err
	}

	logger.Info("提现订单处理成功",
		logger.String("order_id", id),
		logger.Int("uid", order.UID),
		logger.Float64("amount", order.Amount),
	)

	return nil
}

// BatchProcessOrders 批量处理订单
func (s *WithdrawOrderService) BatchProcessOrders(orderIDs []string, mgrID int) (int, int, error) {
	successCount := 0
	failCount := 0

	for _, id := range orderIDs {
		err := s.ProcessOrder(id, mgrID)
		if err != nil {
			failCount++
			logger.Errorw("批量处理订单失败",
				"order_id", id,
				"error", err,
			)
		} else {
			successCount++
		}
	}

	return successCount, failCount, nil
}
