package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v84"
)

type SubscribeRequest struct {
	Email           string `json:"email" binding:"required"`
	PaymentMethodID string `json:"payment_method_id"`
	PriceID         string `json:"price_id" binding:"required"`
}

type UpdateSubscriptionRequest struct {
	SubscriptionID string `json:"subscription_id" binding:"required"`
	NewPriceID     string `json:"new_price_id" binding:"required"`
}

var StripeClient *stripe.Client

func CreateSubscription(c *gin.Context) {
	var req SubscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := context.Background()

	// 1. Create Stripe Customer
	customerParams := &stripe.CustomerCreateParams{
		Email: stripe.String(req.Email),
	}

	if req.PaymentMethodID != "" {
		customerParams.PaymentMethod = stripe.String(req.PaymentMethodID)
		customerParams.InvoiceSettings = &stripe.CustomerCreateInvoiceSettingsParams{
			DefaultPaymentMethod: stripe.String(req.PaymentMethodID),
		}
	}

	customer, err := StripeClient.V1Customers.Create(ctx, customerParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create customer: " + err.Error()})
		return
	}

	// 2. Create Subscription
	subParams := &stripe.SubscriptionCreateParams{
		Customer: stripe.String(customer.ID),
		Items: []*stripe.SubscriptionCreateItemParams{
			{
				Price: stripe.String(req.PriceID),
			},
		},
	}

	if req.PaymentMethodID != "" {
		subParams.PaymentBehavior = stripe.String("default_incomplete")
		subParams.PaymentSettings = &stripe.SubscriptionCreatePaymentSettingsParams{
			SaveDefaultPaymentMethod: stripe.String("on_subscription"),
		}
		subParams.Expand = stripe.StringSlice([]string{"latest_invoice.confirmation_secret"})
	}

	subscription, err := StripeClient.V1Subscriptions.Create(ctx, subParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create subscription: " + err.Error()})
		return
	}

	response := gin.H{
		"subscription_id": subscription.ID,
		"customer_id":     customer.ID,
		"status":          subscription.Status,
	}

	if subscription.LatestInvoice != nil && subscription.LatestInvoice.ConfirmationSecret != nil {
		response["client_secret"] = subscription.LatestInvoice.ConfirmationSecret.ClientSecret
	}

	c.JSON(http.StatusOK, response)
}

func UpdateSubscription(c *gin.Context) {
	var req UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := context.Background()

	// 1. Retrieve the existing subscription to get the current item ID
	subscription, err := StripeClient.V1Subscriptions.Retrieve(ctx, req.SubscriptionID, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve subscription: " + err.Error()})
		return
	}

	if len(subscription.Items.Data) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Subscription has no items"})
		return
	}

	// 2. Update the subscription by replacing the current price with the new one
	updateParams := &stripe.SubscriptionUpdateParams{
		Items: []*stripe.SubscriptionUpdateItemParams{
			{
				ID:    stripe.String(subscription.Items.Data[0].ID),
				Price: stripe.String(req.NewPriceID),
			},
		},
		ProrationBehavior: stripe.String("create_prorations"),
	}

	updated, err := StripeClient.V1Subscriptions.Update(ctx, req.SubscriptionID, updateParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update subscription: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"subscription_id": updated.ID,
		"status":          updated.Status,
		"price_id":        req.NewPriceID,
	})
}

func GetPlans(c *gin.Context) {
	ctx := context.Background()

	params := &stripe.PriceListParams{
		Active: stripe.Bool(true),
		Type:   stripe.String("recurring"),
	}
	params.AddExpand("data.product")

	var plans []gin.H
	for price, err := range StripeClient.V1Prices.List(ctx, params) {
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch plans: " + err.Error()})
			return
		}

		productName := ""
		if price.Product != nil {
			productName = price.Product.Name
		}

		plans = append(plans, gin.H{
			"price_id":     price.ID,
			"product_name": productName,
			"unit_amount":  price.UnitAmount,
			"currency":     price.Currency,
			"interval":     price.Recurring.Interval,
		})
	}

	c.JSON(http.StatusOK, gin.H{"plans": plans})
}
