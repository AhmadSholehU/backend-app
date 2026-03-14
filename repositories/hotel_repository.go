package repositories

import "backend-app/models"

// Interface mendefinisikan "kontrak" fungsi yang harus ada
type HotelRepository interface {
	GetAllHotels() []models.Hotel
}

// Struct implementasi
type hotelRepositoryImpl struct{}

// Fungsi pembuat instance repository
func NewHotelRepository() HotelRepository {
	return &hotelRepositoryImpl{}
}

// Implementasi fungsi dari interface
func (r *hotelRepositoryImpl) GetAllHotels() []models.Hotel {
	return []models.Hotel{
		{ID: 1, Name: "Grand Hyatt Jakarta", Location: "Thamrin, Jakarta", Price: 2500000, Rating: 4.8, HasPool: true, IsPromo: false, Image: "https://images.unsplash.com/photo-1773062177647-76cf543b1795?q=80&w=870&auto=format&fit=crop&ixlib=rb-4.1.0&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D"},
		{ID: 2, Name: "The Langham", Location: "SCBD, Jakarta", Price: 3200000, Rating: 4.9, HasPool: true, IsPromo: true, Image: "https://images.unsplash.com/photo-1773098587128-6b3f56533245?q=80&w=870&auto=format&fit=crop&ixlib=rb-4.1.0&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D"},
		{ID: 3, Name: "Artotel Thamrin", Location: "Menteng, Jakarta", Price: 800000, Rating: 4.4, HasPool: false, IsPromo: true, Image: "https://images.unsplash.com/photo-1773061696034-97a41cce1761?q=80&w=870&auto=format&fit=crop&ixlib=rb-4.1.0&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D"},
	}
}