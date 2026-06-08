package repository

import (
	"gotest/internal/db"
	"gotest/internal/model"

	"gorm.io/gorm"
)

// UserStatisticsRepository 用户统计仓库（用于联表查询和用户分类）
type UserStatisticsRepository struct {
	db *gorm.DB
}

// NewUserStatisticsRepository 创建用户统计仓库实例
func NewUserStatisticsRepository() *UserStatisticsRepository {
	return &UserStatisticsRepository{
		db: db.GetDB(),
	}
}

// FirstChargeUser 查询首充用户（有订单的用户）
func (r *UserStatisticsRepository) FirstChargeUser(users *[]model.User, page, pageSize int) (int64, error) {
	var total int64
	offset := (page - 1) * pageSize

	// 查询有订单的用户
	query := r.db.Table("users").
		Select("users.*").
		Joins("INNER JOIN `order` ON `order`.uid = users.id").
		Group("users.id")

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}

	// 分页查询
	if err := query.Offset(offset).Limit(pageSize).Find(users).Error; err != nil {
		return 0, err
	}

	return total, nil
}

// NoChargeUser 查询未充值用户（没有订单的用户）
func (r *UserStatisticsRepository) NoChargeUser(users *[]model.User, page, pageSize int) (int64, error) {
	var total int64
	offset := (page - 1) * pageSize

	// 查询没有订单的用户
	query := r.db.Table("users").
		Select("users.*").
		Where("NOT EXISTS (SELECT 1 FROM `order` WHERE `order`.uid = users.id)")

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}

	// 分页查询
	if err := query.Offset(offset).Limit(pageSize).Find(users).Error; err != nil {
		return 0, err
	}

	return total, nil
}

// OldCustomer 查询老客（有多次订单的用户）
func (r *UserStatisticsRepository) OldCustomer(users *[]model.User, page, pageSize int, minOrderCount int) (int64, error) {
	var total int64
	offset := (page - 1) * pageSize

	// 查询有多次订单的用户
	query := r.db.Table("users").
		Select("users.*, COUNT(`order`.id) as order_count").
		Joins("INNER JOIN `order` ON `order`.uid = users.id").
		Group("users.id").
		Having("COUNT(`order`.id) >= ?", minOrderCount)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}

	// 分页查询
	if err := query.Offset(offset).Limit(pageSize).Find(users).Error; err != nil {
		return 0, err
	}

	return total, nil
}

// UserWithOrderInfo 查询用户及其订单信息（联表查询）
type UserWithOrderInfo struct {
	model.User
	OrderCount  int64   `json:"order_count"`
	TotalAmount int64   `json:"total_amount"`
	LastOrderAt int64   `json:"last_order_at"`
	IsCharged   bool    `json:"is_charged"`
}

// GetUserWithOrderInfo 获取用户及其订单统计信息
func (r *UserStatisticsRepository) GetUserWithOrderInfo(userID uint) (*UserWithOrderInfo, error) {
	var result UserWithOrderInfo

	err := r.db.Table("users").
		Select(`users.*, 
				COUNT(`+"`order`"+`.id) as order_count,
				COALESCE(SUM(`+"`order`"+`.price), 0) as total_amount,
				MAX(`+"`order`"+`.createTime) as last_order_at`).
		Joins("LEFT JOIN `order` ON `order`.uid = users.id").
		Where("users.id = ?", userID).
		Group("users.id").
		First(&result).Error

	if err != nil {
		return nil, err
	}

	result.IsCharged = result.OrderCount > 0
	return &result, nil
}

// ListUserWithOrderInfo 批量获取用户及其订单统计信息
func (r *UserStatisticsRepository) ListUserWithOrderInfo(users *[]UserWithOrderInfo, page, pageSize int) (int64, error) {
	var total int64
	offset := (page - 1) * pageSize

	query := r.db.Table("users").
		Select(`users.*, 
				COUNT(`+"`order`"+`.id) as order_count,
				COALESCE(SUM(`+"`order`"+`.price), 0) as total_amount,
				MAX(`+"`order`"+`.createTime) as last_order_at,
				CASE WHEN COUNT(`+"`order`"+`.id) > 0 THEN true ELSE false END as is_charged`).
		Joins("LEFT JOIN `order` ON `order`.uid = users.id").
		Group("users.id")

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}

	// 分页查询
	if err := query.Offset(offset).Limit(pageSize).Find(users).Error; err != nil {
		return 0, err
	}

	return total, nil
}

// UserWithWithdrawInfo 查询用户及其提现信息
type UserWithWithdrawInfo struct {
	model.User
	WithdrawCount   int64   `json:"withdraw_count"`
	TotalWithdraw   float64 `json:"total_withdraw"`
	SuccessWithdraw float64 `json:"success_withdraw"`
	LastWithdrawAt  int64   `json:"last_withdraw_at"`
}

// GetUserWithWithdrawInfo 获取用户及其提现统计信息
func (r *UserStatisticsRepository) GetUserWithWithdrawInfo(userID uint) (*UserWithWithdrawInfo, error) {
	var result UserWithWithdrawInfo

	err := r.db.Table("users").
		Select(`users.*, 
				COUNT(withdraworder.id) as withdraw_count,
				COALESCE(SUM(withdraworder.amount), 0) as total_withdraw,
				COALESCE(SUM(CASE WHEN withdraworder.isSendOk = 3 THEN withdraworder.amount ELSE 0 END), 0) as success_withdraw,
				MAX(withdraworder.createTime) as last_withdraw_at`).
		Joins("LEFT JOIN withdraworder ON withdraworder.uid = users.id").
		Where("users.id = ?", userID).
		Group("users.id").
		First(&result).Error

	if err != nil {
		return nil, err
	}

	return &result, nil
}

// UserFullInfo 查询用户完整信息（订单+提现）
type UserFullInfo struct {
	model.User
	OrderCount        int64   `json:"order_count"`
	TotalOrderAmount  int64   `json:"total_order_amount"`
	WithdrawCount     int64   `json:"withdraw_count"`
	TotalWithdraw     float64 `json:"total_withdraw"`
	SuccessWithdraw   float64 `json:"success_withdraw"`
	FailedWithdraw    float64 `json:"failed_withdraw"`
	IsCharged         bool    `json:"is_charged"`
	IsWithdrawn       bool    `json:"is_withdrawn"`
	LastOrderAt       int64   `json:"last_order_at"`
	LastWithdrawAt    int64   `json:"last_withdraw_at"`
	FirstChargeAt     int64   `json:"first_charge_at"`
}

// GetUserFullInfo 获取用户完整信息（订单+提现统计）
func (r *UserStatisticsRepository) GetUserFullInfo(userID uint) (*UserFullInfo, error) {
	var result UserFullInfo

	err := r.db.Table("users").
		Select(`users.*,
				COUNT(DISTINCT `+"`order`"+`.id) as order_count,
				COALESCE(SUM(DISTINCT `+"`order`"+`.price), 0) as total_order_amount,
				COUNT(DISTINCT withdraworder.id) as withdraw_count,
				COALESCE(SUM(DISTINCT CASE WHEN withdraworder.id IS NOT NULL THEN withdraworder.amount END), 0) as total_withdraw,
				COALESCE(SUM(CASE WHEN withdraworder.isSendOk = 3 THEN withdraworder.amount ELSE 0 END), 0) as success_withdraw,
				COALESCE(SUM(CASE WHEN withdraworder.isSendOk = 4 THEN withdraworder.amount ELSE 0 END), 0) as failed_withdraw,
				CASE WHEN COUNT(DISTINCT `+"`order`"+`.id) > 0 THEN true ELSE false END as is_charged,
				CASE WHEN COUNT(DISTINCT withdraworder.id) > 0 THEN true ELSE false END as is_withdrawn,
				MAX(`+"`order`"+`.createTime) as last_order_at,
				MAX(withdraworder.createTime) as last_withdraw_at,
				MIN(`+"`order`"+`.createTime) as first_charge_at`).
		Joins("LEFT JOIN `order` ON `order`.uid = users.id").
		Joins("LEFT JOIN withdraworder ON withdraworder.uid = users.id").
		Where("users.id = ?", userID).
		Group("users.id").
		First(&result).Error

	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetStatistics 获取平台统计数据
type PlatformStatistics struct {
	TotalUsers          int64   `json:"total_users"`
	ChargedUsers        int64   `json:"charged_users"`
	UnchargedUsers      int64   `json:"uncharged_users"`
	OldCustomers        int64   `json:"old_customers"`
	TotalOrders         int64   `json:"total_orders"`
	TotalOrderAmount    int64   `json:"total_order_amount"`
	TotalWithdrawOrders int64   `json:"total_withdraw_orders"`
	TotalWithdrawAmount float64 `json:"total_withdraw_amount"`
}

// GetPlatformStatistics 获取平台整体统计数据
func (r *UserStatisticsRepository) GetPlatformStatistics() (*PlatformStatistics, error) {
	var stats PlatformStatistics

	// 总用户数
	r.db.Model(&model.User{}).Count(&stats.TotalUsers)

	// 已充值用户数
	r.db.Table("users").
		Select("COUNT(DISTINCT users.id)").
		Joins("INNER JOIN `order` ON `order`.uid = users.id").
		Count(&stats.ChargedUsers)

	// 未充值用户数
	stats.UnchargedUsers = stats.TotalUsers - stats.ChargedUsers

	// 老客数（订单数>=2）
	r.db.Table("users").
		Select("COUNT(DISTINCT users.id)").
		Joins("INNER JOIN `order` ON `order`.uid = users.id").
		Group("users.id").
		Having("COUNT(`order`.id) >= 2").
		Count(&stats.OldCustomers)

	// 总订单数
	r.db.Model(&model.Order{}).Count(&stats.TotalOrders)

	// 总订单金额
	r.db.Model(&model.Order{}).Select("COALESCE(SUM(price), 0)").Scan(&stats.TotalOrderAmount)

	// 总提现订单数
	r.db.Model(&model.WithdrawOrder{}).Count(&stats.TotalWithdrawOrders)

	// 总提现金额
	r.db.Model(&model.WithdrawOrder{}).Select("COALESCE(SUM(amount), 0)").Scan(&stats.TotalWithdrawAmount)

	return &stats, nil
}
