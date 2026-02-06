package services

import (
	"example/internal/domain"
)

type OrdersRepository interface {
	Create(order *domain.Order) error
	GetAll() ([]*domain.Order, error)
}

type OrdersService struct {
	ordersRepository OrdersRepository
}

func NewOrdersService(
	ordersRepository OrdersRepository,
) *OrdersService {
	return &OrdersService{
		ordersRepository: ordersRepository,
	}
}

func (o *OrdersService) Create(order *domain.Order) (*domain.Order, error) {
	if err := o.validateCreateOrder(order); err != nil {
		return nil, err
	}

	if err := o.ordersRepository.Create(order); err != nil {
		return nil, err
	}

	return order, nil
}

func (o *OrdersService) GetAll() ([]*domain.Order, error) {
	return o.ordersRepository.GetAll()
}

func (o *OrdersService) validateCreateOrder(order *domain.Order) error {
	if order.From.After(order.To) {
		return domain.ErrValidation
	}
	if order.HotelID == "" || order.RoomTypeID == "" || order.UserEmail == "" {
		return domain.ErrValidation
	}
	return nil
}
