package repository

import (
	"gotest/internal/db"

	"gorm.io/gorm"
)

type Order struct {
}

type RwPayRepository struct {
	db *gorm.DB
}

func NewRwPayRepository() *RwPayRepository {
	return &RwPayRepository{
		db: db.GetDB(),
	}
}

// 创建订单

func (r *RwPayRepository) CreateOrder(order *Order) error {
	result := r.db.Create(order)
	return result.Error
}
