package repositories

import (
	"example/internal/domain"
	"example/internal/services"
	"sync"
)

var _ services.OrdersRepository = (*orderMemoryRepository)(nil)

type orderMemoryRepository struct {
	orders []*domain.Order
	// rooms  []domain.Room
	nextID int
	mu     sync.RWMutex
}

func NewOrdersMemoryRepository(
// knownRooms []domain.Room
) services.OrdersRepository {
	return &orderMemoryRepository{
		orders: make([]*domain.Order, 0),
		// rooms:  knownRooms,
	}
}

func (o *orderMemoryRepository) Create(order *domain.Order) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	// if !o.isKnownRoom(order.HotelID, order.RoomTypeID) {
	// 	return fmt.Errorf("unknown room")
	// }

	// if !o.isRoomAvailable(order.HotelID, order.RoomTypeID, order.From, order.To) {
	// 	return fmt.Errorf("room not available")
	// }
	if order.ID == 0 {
		o.nextID++
		order.ID = o.nextID
	}

	o.orders = append(o.orders, order)
	return nil
}

// func (o *orderMemoryRepository) isRoomAvailable(hotelID, roomID string, from, to time.Time) bool {
// 	for _, order := range o.orders {
// 		if order.HotelID != hotelID || order.RoomTypeID != roomID {
// 			continue
// 		}
// 		if order.From.Before(to) && order.To.After(from) {
// 			return false
// 		}
// 	}
// 	return true
// }

// func (o *orderMemoryRepository) isKnownRoom(hotelID, roomID string) bool {
// 	for _, room := range o.rooms {
// 		if room.HotelID == hotelID && room.RoomTypeID == roomID {
// 			return true
// 		}
// 	}
// 	return false
// }

func (o *orderMemoryRepository) GetAll() ([]*domain.Order, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	res := make([]*domain.Order, len(o.orders))
	for i, ord := range o.orders {
		cp := *ord
		res[i] = &cp
	}
	return res, nil
}
