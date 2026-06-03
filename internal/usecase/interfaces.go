package usecase

import "ordersystem/internal/domain/entity"

type OrderRepositoryInterface interface {
	Save(order *entity.Order) error
	FindAll() ([]entity.Order, error)
}
