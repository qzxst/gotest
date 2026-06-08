package repository

import (
	"gotest/internal/db"

	"gorm.io/gorm"
)

// OnlineRepository 在线仓库
type OnlineRepository struct {
	db *gorm.DB
}

// NewOnlineRepository 创建在线仓库实例
func NewOnlineRepository() *OnlineRepository {
	return &OnlineRepository{
		db: db.GetDB(),
	}
}
