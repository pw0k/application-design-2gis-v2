package services

import (
	"errors"
	"example/internal/api"

	"example/internal/domain"
)

var _ api.OrdersService = (*ordersService)(nil)

type OrdersRepository interface {
	Create(order *domain.Order) error
	GetAll() ([]*domain.Order, error)
}

type ordersService struct {
	ordersRepository OrdersRepository
}

func NewOrdersService(
	ordersRepository OrdersRepository,
) api.OrdersService {
	return &ordersService{
		ordersRepository: ordersRepository,
	}
}

func (o *ordersService) Create(order *domain.Order) (*domain.Order, error) {
	if err := o.validateCreateOrder(order); err != nil {
		return nil, err
	}

	if err := o.ordersRepository.Create(order); err != nil {
		return nil, err
	}

	return order, nil
}

func (o *ordersService) GetAll() ([]*domain.Order, error) {
	return o.ordersRepository.GetAll()
}

func (o *ordersService) validateCreateOrder(order *domain.Order) error {
	if order.From.After(order.To) {
		return errors.New("from after to")
	}
	return nil
}
