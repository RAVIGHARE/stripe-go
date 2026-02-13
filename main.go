package main

import (
	"log"

	"stripe-go/config"
	"stripe-go/database"
	"stripe-go/handlers"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v84"
)

func main() {
	cfg := config.Load()

	// Connect to PostgreSQL
	database.Connect(cfg.DatabaseURL)

	// Initialize Stripe client
	handlers.StripeClient = stripe.NewClient(cfg.StripeSecretKey)
	handlers.WebhookSecret = cfg.StripeWebhookSecret

	// Setup Gin router
	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/subscribe", handlers.CreateSubscription)
		api.PUT("/subscribe", handlers.UpdateSubscription)
		api.POST("/webhook", handlers.HandleWebhook)
		api.GET("/plans", handlers.GetPlans)
	}

	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
