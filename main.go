package main

import (
	"backend-app/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Inisialisasi router Gin
	router := gin.Default()

	// Setup CORS agar Nuxt (localhost:3000) tidak diblokir
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"}, // URL Nuxt Anda
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// Panggil pendaftaran rute
	routes.SetupRoutes(router)

	// Jalankan server di port 8080
	router.Run(":8080")
}