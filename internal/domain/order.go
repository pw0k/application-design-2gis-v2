package domain

import "time"


type Order struct {
	ID         int       
	HotelID    string    
	RoomTypeID string    
	UserEmail  string    
	From       time.Time 
	To         time.Time 
}