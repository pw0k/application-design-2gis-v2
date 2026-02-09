package services

import (
	"errors"
	"example/internal/domain"
)

type OrdersRepository interface {
	Create(order *domain.Order) error
	GetAll() ([]*domain.Order, error)
}

type RoomsRepository interface {
	Get(hotelID, roomTypeID string) (*domain.Room, error)
	Save(room *domain.Room) error
	WithLock(fn func() error) error
}

type OrdersService struct {
	ordersRepository OrdersRepository
	roomsRepository  RoomsRepository
}

func NewOrdersService(
	ordersRepository OrdersRepository,
	roomsRepository RoomsRepository,
) *OrdersService {
	return &OrdersService{
		ordersRepository: ordersRepository,
		roomsRepository:  roomsRepository,
	}
}

func (o *OrdersService) Create(order *domain.Order) (*domain.Order, error) {
	if err := o.validateCreateOrder(order); err != nil {
		return nil, err
	}

	err := o.roomsRepository.WithLock(func() error {
		room, err := o.roomsRepository.Get(order.HotelID, order.RoomTypeID)
		if err != nil {
			return err
		}
		err = o.validateAvailability(room, order)
		if err != nil {
			return err
		}

		fromDay := order.From.Day()
		toDay := order.To.Day()
		for d := fromDay; d < toDay; d++ {
			room.Calendar.Days[d-1] = true
		}

		err = o.roomsRepository.Save(room)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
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

func (s *OrdersService) validateCreateOrder(order *domain.Order) error {
	if order.HotelID == "" || order.RoomTypeID == "" || order.UserEmail == "" {
		return domain.NewValidationError("missing required fields")
	}
	if order.From.After(order.To) {
		return domain.NewValidationError("room not available")
	}

	fromDay := order.From.Day()
	toDay := order.To.Day()
	if fromDay < 1 || toDay > 31 || fromDay >= toDay {
		return domain.NewValidationError("invalid date range")
	}
	return nil
}

func (s *OrdersService) validateAvailability(room *domain.Room, order *domain.Order) error {
	fromDay := order.From.Day()
	toDay := order.To.Day()

	for d := fromDay; d < toDay; d++ {
		if room.Calendar.Days[d-1] {
			return errors.New("room not available")
		}
	}
	return nil
}
