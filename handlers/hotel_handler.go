package handlers

import (
	"backend-app/repositories"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HotelHandler struct {
	Repo repositories.HotelRepository
}

// Pembuat instance handler yang membutuhkan repository
func NewHotelHandler(repo repositories.HotelRepository) *HotelHandler {
	return &HotelHandler{Repo: repo}
}

// Logika ketika rute dipanggil
func (h *HotelHandler) GetHotels(c *gin.Context) {
	// Panggil repository
	hotels := h.Repo.GetAllHotels()

	// Kirim response JSON ke Frontend
	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data":    hotels,
	})
}