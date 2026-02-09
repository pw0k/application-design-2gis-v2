package domain

type Room struct {
	HotelID    string
	RoomTypeID string
	Calendar   Calendar
}

type Calendar struct {
	Days [31]bool
}
