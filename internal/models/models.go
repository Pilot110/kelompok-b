package models

type Field struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	PricePerHour int    `json:"price_per_hour"`
	Active       bool   `json:"active"`
}

type Renter struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type Booking struct {
	ID         int    `json:"id"`
	FieldID    int    `json:"field_id"`
	RenterID   int    `json:"renter_id"`
	Date       string `json:"date"`       
	StartHour  int    `json:"start_hour"` 
	Duration   int    `json:"duration"`   
	TotalPrice int    `json:"total_price"`
	Status     string `json:"status"` 
	CreatedAt  string `json:"created_at"`
}

type DataStore struct {
	Fields        []Field   `json:"fields"`
	Renters       []Renter  `json:"renters"`
	Bookings      []Booking `json:"bookings"`
	NextFieldID   int       `json:"next_field_id"`
	NextRenterID  int       `json:"next_renter_id"`
	NextBookingID int       `json:"next_booking_id"`
}

type AvailableSlot struct {
	FieldID   int    `json:"field_id"`
	FieldName string `json:"field_name"`
	Date      string `json:"date"`
	StartHour int    `json:"start_hour"`
	EndHour   int    `json:"end_hour"`
	Price     int    `json:"price"`
	Status    string `json:"status"`
}
