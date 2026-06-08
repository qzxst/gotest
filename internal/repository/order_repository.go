package repository

import (
	"gotest/internal/db"
	"gotest/internal/model"

	"gorm.io/gorm"
)

// OrderRepository 订单仓库
type OrderRepository struct {
	db *gorm.DB
}

// NewOrderRepository 创建订单仓库实例
func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		db: db.GetDB(),
	}
}

// Create 创建订单
func (r *OrderRepository) Create(order *model.Order) error {
	return r.db.Create(order).Error
}

// GetByID 根据ID获取订单
func (r *OrderRepository) GetByID(order *model.Order, id string) error {
	return r.db.Where("id = ?", id).First(order).Error
}

// GetByProviderOrderID 根据提供商订单ID获取
func (r *OrderRepository) GetByProviderOrderID(order *model.Order, providerOrderID string) error {
	return r.db.Where("providerOrderId = ?", providerOrderID).First(order).Error
}

// Update 更新订单
func (r *OrderRepository) Update(order *model.Order) error {
	return r.db.Save(order).Error
}

// UpdateStatus 更新订单状态
func (r *OrderRepository) UpdateStatus(id string, status int16, updateTime int64) error {
	return r.db.Model(&model.Order{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updateTime": updateTime,
		}).Error
}

// Delete 删除订单
func (r *OrderRepository) Delete(id string) error {
	return r.db.Delete(&model.Order{}, "id = ?", id).Error
}

// List 分页查询订单列表
func (r *OrderRepository) List(orders *[]model.Order, page, pageSize int, where interface{}, args ...interface{}) (int64, error) {
	var total int64
	offset := (page - 1) * pageSize

	query := r.db.Model(&model.Order{})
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

// ListByUID 根据用户ID查询订单列表
func (r *OrderRepository) ListByUID(orders *[]model.Order, uid int, page, pageSize int) (int64, error) {
	return r.List(orders, page, pageSize, "uid = ?", uid)
}

// ListByStatus 根据状态查询订单列表
func (r *OrderRepository) ListByStatus(orders *[]model.Order, status int16, page, pageSize int) (int64, error) {
	return r.List(orders, page, pageSize, "status = ?", status)
}

// CountByStatus 统计指定状态的订单数量
func (r *OrderRepository) CountByStatus(status int16) (int64, error) {
	var count int64
	err := r.db.Model(&model.Order{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

// GetTotalAmount 获取订单总金额
func (r *OrderRepository) GetTotalAmount() (int64, error) {
	var total int64
	err := r.db.Model(&model.Order{}).Select("COALESCE(SUM(price), 0)").Scan(&total).Error
	return total, err
}

// CountByUID 统计用户订单数量
func (r *OrderRepository) CountByUID(uid int) (int64, error) {
	var count int64
	err := r.db.Model(&model.Order{}).Where("uid = ?", uid).Count(&count).Error
	return count, err
}

// HasOrderByUID 检查用户是否有订单
func (r *OrderRepository) HasOrderByUID(uid int) (bool, error) {
	var count int64
	err := r.db.Model(&model.Order{}).Where("uid = ?", uid).Count(&count).Error
	return count > 0, err
}

// GetFirstOrderByUID 获取用户的第一笔订单
func (r *OrderRepository) GetFirstOrderByUID(uid int) (*model.Order, error) {
	var order model.Order
	err := r.db.Where("uid = ?", uid).Order("createTime asc").First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// GetLastOrderByUID 获取用户的最后一笔订单
func (r *OrderRepository) GetLastOrderByUID(uid int) (*model.Order, error) {
	var order model.Order
	err := r.db.Where("uid = ?", uid).Order("createTime desc").First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}
