package repository

import (
	"gotest/internal/db"
	"gotest/internal/model"

	"gorm.io/gorm"
)

// WithdrawOrderRepository 提现订单仓库
type WithdrawOrderRepository struct {
	db *gorm.DB
}

// NewWithdrawOrderRepository 创建提现订单仓库实例
func NewWithdrawOrderRepository() *WithdrawOrderRepository {
	return &WithdrawOrderRepository{
		db: db.GetDB(),
	}
}

// Create 创建提现订单
func (r *WithdrawOrderRepository) Create(order *model.WithdrawOrder) error {
	return r.db.Create(order).Error
}

// GetByID 根据ID获取提现订单
func (r *WithdrawOrderRepository) GetByID(order *model.WithdrawOrder, id string) error {
	return r.db.Where("id = ?", id).First(order).Error
}

// GetByProviderOrderID 根据提供商订单ID获取
func (r *WithdrawOrderRepository) GetByProviderOrderID(order *model.WithdrawOrder, providerOrderID string) error {
	return r.db.Where("providerOrderId = ?", providerOrderID).First(order).Error
}

// Update 更新提现订单
func (r *WithdrawOrderRepository) Update(order *model.WithdrawOrder) error {
	return r.db.Save(order).Error
}

// UpdateStatus 更新订单状态
func (r *WithdrawOrderRepository) UpdateStatus(id string, status int, mgrID int, updateTime int64) error {
	return r.db.Model(&model.WithdrawOrder{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"isSendOk":   status,
			"mgrId":      mgrID,
			"updateTime": updateTime,
		}).Error
}

// Delete 删除提现订单
func (r *WithdrawOrderRepository) Delete(id string) error {
	return r.db.Delete(&model.WithdrawOrder{}, "id = ?", id).Error
}

// List 分页查询提现订单列表
func (r *WithdrawOrderRepository) List(orders *[]model.WithdrawOrder, page, pageSize int, where interface{}, args ...interface{}) (int64, error) {
	var total int64
	offset := (page - 1) * pageSize

	query := r.db.Model(&model.WithdrawOrder{})
	if where != nil {
		query = query.Where(where, args...)
	}

	query = query.Order("createTime desc")
	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}

	// 分页查询
	if err := query.Offset(offset).Limit(pageSize).Find(orders).Error; err != nil {
		return 0, err
	}

	return total, nil
}

// ListByUID 根据用户ID查询提现订单列表
func (r *WithdrawOrderRepository) ListByUID(orders *[]model.WithdrawOrder, uid int, page, pageSize int) (int64, error) {
	return r.List(orders, page, pageSize, "uid = ?", uid)
}

// ListByStatus 根据状态查询提现订单列表
func (r *WithdrawOrderRepository) ListByStatus(orders *[]model.WithdrawOrder, status int, page, pageSize int) (int64, error) {
	return r.List(orders, page, pageSize, "isSendOk = ?", status)
}

// CountByStatus 统计指定状态的订单数量
func (r *WithdrawOrderRepository) CountByStatus(status int) (int64, error) {
	var count int64
	err := r.db.Model(&model.WithdrawOrder{}).Where("isSendOk = ?", status).Count(&count).Error
	return count, err
}

// GetTotalAmount 获取提现总金额
func (r *WithdrawOrderRepository) GetTotalAmount() (float64, error) {
	var total float64
	err := r.db.Model(&model.WithdrawOrder{}).Select("COALESCE(SUM(amount), 0)").Scan(&total).Error
	return total, err
}
