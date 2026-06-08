package service

import (
	"gotest/internal/model"
	"gotest/internal/repository"
)

// UserStatisticsService 用户统计服务
type UserStatisticsService struct {
	repo *repository.UserStatisticsRepository
}

// NewUserStatisticsService 创建用户统计服务实例
func NewUserStatisticsService() *UserStatisticsService {
	return &UserStatisticsService{
		repo: repository.NewUserStatisticsRepository(),
	}
}

// GetFirstChargeUsers 获取首充用户列表
func (s *UserStatisticsService) GetFirstChargeUsers(page, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	total, err := s.repo.FirstChargeUser(&users, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// GetNoChargeUsers 获取未充值用户列表
func (s *UserStatisticsService) GetNoChargeUsers(page, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	total, err := s.repo.NoChargeUser(&users, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// GetOldCustomers 获取老客列表（多次下单的用户）
func (s *UserStatisticsService) GetOldCustomers(page, pageSize int, minOrderCount int) ([]model.User, int64, error) {
	var users []model.User
	total, err := s.repo.OldCustomer(&users, page, pageSize, minOrderCount)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// GetUserWithOrderInfo 获取用户及其订单统计信息
func (s *UserStatisticsService) GetUserWithOrderInfo(userID uint) (*repository.UserWithOrderInfo, error) {
	return s.repo.GetUserWithOrderInfo(userID)
}

// ListUserWithOrderInfo 批量获取用户及其订单统计信息
func (s *UserStatisticsService) ListUserWithOrderInfo(page, pageSize int) ([]repository.UserWithOrderInfo, int64, error) {
	var users []repository.UserWithOrderInfo
	total, err := s.repo.ListUserWithOrderInfo(&users, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// GetUserWithWithdrawInfo 获取用户及其提现统计信息
func (s *UserStatisticsService) GetUserWithWithdrawInfo(userID uint) (*repository.UserWithWithdrawInfo, error) {
	return s.repo.GetUserWithWithdrawInfo(userID)
}

// GetUserFullInfo 获取用户完整信息（订单+提现统计）
func (s *UserStatisticsService) GetUserFullInfo(userID uint) (*repository.UserFullInfo, error) {
	return s.repo.GetUserFullInfo(userID)
}

// GetPlatformStatistics 获取平台整体统计数据
func (s *UserStatisticsService) GetPlatformStatistics() (*repository.PlatformStatistics, error) {
	return s.repo.GetPlatformStatistics()
}
