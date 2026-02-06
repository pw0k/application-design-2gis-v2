package dto

import (
	"example/internal/domain"
	"time"
)

type Order struct {
	ID         int       `json:"id"`
	HotelID    string    `json:"hotel_id"`
	RoomTypeID string    `json:"room_id"`
	UserEmail  string    `json:"email"`
	From       time.Time `json:"from"`
	To         time.Time `json:"to"`
}

func OrderToDomain(o *Order) *domain.Order {
	return &domain.Order{
		ID:         o.ID,
		HotelID:    o.HotelID,
		RoomTypeID: o.RoomTypeID,
		UserEmail:  o.UserEmail,
		From:       o.From,
		To:         o.To,
	}
}

func OrderFromDomain(o *domain.Order) *Order {
	return &Order{
		ID:         o.ID,
		HotelID:    o.HotelID,
		RoomTypeID: o.RoomTypeID,
		UserEmail:  o.UserEmail,
		From:       o.From,
		To:         o.To,
	}
}

func OrdersFromDomain(orders []*domain.Order) []*Order {
	ordersDTO := make([]*Order, len(orders))
	for i, order := range orders {
		ordersDTO[i] = OrderFromDomain(order)
	}
	return ordersDTO
}
