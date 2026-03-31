package main

import (
	"log"
	"net/http"

	"stripe-go/config"
	"stripe-go/database"
	"stripe-go/handlers"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v84"
)

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func main() {
	cfg := config.Load()

	// Connect to PostgreSQL
	database.Connect(cfg.DatabaseURL)

	// Initialize Stripe client
	handlers.StripeClient = stripe.NewClient(cfg.StripeSecretKey)
	handlers.StripePublishableKey = cfg.StripePublishableKey
	handlers.WebhookSecret = cfg.StripeWebhookSecret

	// Setup Gin router
	r := gin.Default()
	r.Use(corsMiddleware())

	api := r.Group("/api")
	{
		api.GET("/config", handlers.GetConfig)
		api.GET("/plans", handlers.GetPlans)
		api.POST("/subscribe", handlers.CreateSubscription)
		api.PUT("/subscribe", handlers.UpdateSubscription)
		api.GET("/customer", handlers.GetCustomerInfo)
		api.POST("/create-checkout-session", handlers.CreateCheckoutSession)
		api.GET("/checkout-session", handlers.GetCheckoutSession)
		api.POST("/upgrade-subscription", handlers.UpgradeSubscription)
		api.POST("/downgrade-subscription", handlers.DowngradeSubscription)
		api.POST("/webhook", handlers.HandleWebhook)
	}

	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
