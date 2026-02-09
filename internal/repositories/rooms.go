package repositories

import (
	"errors"
	"example/internal/domain"
	"sync"
)

type roomsMemoryRepository struct {
	mu    sync.Mutex
	rooms map[string]*domain.Room
}

func NewRoomsMemoryRepository() *roomsMemoryRepository {
	repo := &roomsMemoryRepository{
		rooms: make(map[string]*domain.Room),
	}

	data := []domain.Room{
		{HotelID: "reddison", RoomTypeID: "lux"},
		{HotelID: "reddison", RoomTypeID: "premium"},
		{HotelID: "hilton", RoomTypeID: "standard"},
		{HotelID: "hilton", RoomTypeID: "suite"},
	}
	for i := range data {
		room := data[i]
		repo.rooms[room.HotelID+":"+room.RoomTypeID] = &room
	}
	return repo
}

func (r *roomsMemoryRepository) Get(hotelID, roomID string) (*domain.Room, error) {
	room := r.rooms[hotelID+":"+roomID]
	if room == nil {
		return nil, errors.New("room not found")
	}
	return room, nil
}

func (r *roomsMemoryRepository) Save(room *domain.Room) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rooms[room.HotelID+":"+room.RoomTypeID] = room
	return nil
}

func (r *roomsMemoryRepository) WithLock(fn func() error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return fn()
}
