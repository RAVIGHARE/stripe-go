package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"stripe-go/models"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v84"
)

var WebhookSecret string

func HandleWebhook(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	sigHeader := c.GetHeader("Stripe-Signature")

	event, err := stripe.ConstructEvent(body, sigHeader, WebhookSecret)
	if err != nil {
		log.Printf("Webhook signature verification failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid signature"})
		return
	}

	log.Printf("Received event: %s (type: %s)", event.ID, event.Type)

	switch event.Type {
	case "customer.subscription.created":
		handleSubscriptionCreated(event)
	case "customer.subscription.updated":
		handleSubscriptionUpdated(event)
	case "customer.subscription.deleted":
		handleSubscriptionDeleted(event)
	case "invoice.payment_succeeded":
		handlePaymentSucceeded(event)
	default:
		log.Printf("Unhandled event type: %s", event.Type)
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}

func handleSubscriptionCreated(event stripe.Event) {
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		log.Printf("Error parsing subscription: %v", err)
		return
	}

	priceID := ""
	if len(subscription.Items.Data) > 0 {
		priceID = subscription.Items.Data[0].Price.ID
	}

	err := models.UpsertCustomer(
		subscription.Customer.ID,
		"", // email will be updated from invoice event
		subscription.ID,
		priceID,
		string(subscription.Status),
	)
	if err != nil {
		log.Printf("Error saving customer: %v", err)
		return
	}

	log.Printf("Subscription created: customer=%s, subscription=%s, status=%s",
		subscription.Customer.ID, subscription.ID, subscription.Status)
}

func handleSubscriptionUpdated(event stripe.Event) {
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		log.Printf("Error parsing subscription: %v", err)
		return
	}

	priceID := ""
	if len(subscription.Items.Data) > 0 {
		priceID = subscription.Items.Data[0].Price.ID
	}

	err := models.UpsertCustomer(
		subscription.Customer.ID,
		"",
		subscription.ID,
		priceID,
		string(subscription.Status),
	)
	if err != nil {
		log.Printf("Error updating customer: %v", err)
		return
	}

	log.Printf("Subscription updated: customer=%s, status=%s",
		subscription.Customer.ID, subscription.Status)
}

func handleSubscriptionDeleted(event stripe.Event) {
	var subscription stripe.Subscription
	if err := json.Unmarshal(event.Data.Raw, &subscription); err != nil {
		log.Printf("Error parsing subscription: %v", err)
		return
	}

	err := models.UpdateSubscriptionStatus(subscription.ID, "canceled")
	if err != nil {
		log.Printf("Error updating subscription status: %v", err)
		return
	}

	log.Printf("Subscription canceled: customer=%s, subscription=%s",
		subscription.Customer.ID, subscription.ID)
}

func handlePaymentSucceeded(event stripe.Event) {
	var invoice stripe.Invoice
	if err := json.Unmarshal(event.Data.Raw, &invoice); err != nil {
		log.Printf("Error parsing invoice: %v", err)
		return
	}

	// Update email from the invoice if available
	if invoice.CustomerEmail != "" && invoice.Customer != nil {
		subscriptionID := ""
		if invoice.Parent != nil && invoice.Parent.SubscriptionDetails != nil && invoice.Parent.SubscriptionDetails.Subscription != nil {
			subscriptionID = invoice.Parent.SubscriptionDetails.Subscription.ID
		}

		err := models.UpsertCustomer(
			invoice.Customer.ID,
			invoice.CustomerEmail,
			subscriptionID,
			"",
			"active",
		)
		if err != nil {
			log.Printf("Error updating customer email: %v", err)
			return
		}
	}

	log.Printf("Payment succeeded: customer=%s, amount=%d, invoice=%s",
		invoice.Customer.ID, invoice.AmountPaid, invoice.ID)
}
