package routes

import (
	"backend-app/handlers"
	"backend-app/repositories"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	// Inisialisasi dependensi
	hotelRepo := repositories.NewHotelRepository()
	hotelHandler := handlers.NewHotelHandler(hotelRepo)

	// Buat grup API
	api := router.Group("/api/v1")
	{
		api.GET("/hotels", hotelHandler.GetHotels)
	}
}