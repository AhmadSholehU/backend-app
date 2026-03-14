package models

// Struct Hotel dengan tag JSON agar format responsnya rapi
type Hotel struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Location string  `json:"location"`
	Price    int     `json:"price"`
	Rating   float64 `json:"rating"`
	HasPool  bool    `json:"hasPool"`
	IsPromo  bool    `json:"isPromo"`
	Image    string  `json:"image"`
}