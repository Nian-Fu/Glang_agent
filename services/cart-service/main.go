package main

import (
	"glang_agent/common/config"
	"glang_agent/common/database"
	"glang_agent/common/middleware"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadConfig()

	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		api.GET("/cart", GetCart)
		api.POST("/cart", AddToCart)
		api.PUT("/cart/:id", UpdateCartItem)
		api.DELETE("/cart/:id", RemoveFromCart)
		api.DELETE("/cart", ClearCart)
	}

	port := ":" + config.AppConfig.CartServicePort
	log.Printf("Cart Service starting on port %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
