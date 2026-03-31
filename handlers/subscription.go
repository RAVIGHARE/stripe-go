package handlers

import (
	"context"
	"net/http"
	"time"

	"stripe-go/models"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v84"
)

type SubscribeRequest struct {
	Email           string `json:"email" binding:"required"`
	PaymentMethodID string `json:"payment_method_id"`
	PriceID         string `json:"price_id" binding:"required"`
	TrialDays       int64  `json:"trial_days"`
}

type UpdateSubscriptionRequest struct {
	SubscriptionID string `json:"subscription_id" binding:"required"`
	NewPriceID     string `json:"new_price_id" binding:"required"`
}

var StripeClient *stripe.Client
var StripePublishableKey string

func CreateSubscription(c *gin.Context) {
	var req SubscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := context.Background()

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

	subParams := &stripe.SubscriptionCreateParams{
		Customer: stripe.String(customer.ID),
		Items: []*stripe.SubscriptionCreateItemParams{
			{
				Price: stripe.String(req.PriceID),
			},
		},
	}

	if req.TrialDays > 0 {
		subParams.TrialPeriodDays = stripe.Int64(req.TrialDays)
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
		var features []string
		var metadata map[string]string
		if price.Product != nil {
			productName = price.Product.Name
			metadata = price.Product.Metadata
			for _, f := range price.Product.MarketingFeatures {
				features = append(features, f.Name)
			}
		}

		plans = append(plans, gin.H{
			"price_id":           price.ID,
			"product_name":       productName,
			"unit_amount":        price.UnitAmount,
			"currency":           price.Currency,
			"interval":           price.Recurring.Interval,
			"marketing_features": features,
			"metadata":           metadata,
		})
	}

	c.JSON(http.StatusOK, gin.H{"plans": plans})
}

type CheckoutRequest struct {
	Email     string `json:"email" binding:"required"`
	PriceID   string `json:"price_id" binding:"required"`
	TrialDays int64  `json:"trial_days"`
}

func CreateCheckoutSession(c *gin.Context) {
	var req CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := context.Background()

	params := &stripe.CheckoutSessionCreateParams{
		CustomerEmail: stripe.String(req.Email),
		Mode:          stripe.String("subscription"),
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
			{
				Price:    stripe.String(req.PriceID),
				Quantity: stripe.Int64(1),
			},
		},
		SuccessURL: stripe.String("http://localhost:5173/success?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:  stripe.String("http://localhost:5173/cancel"),
	}

	if req.TrialDays > 0 {
		params.SubscriptionData = &stripe.CheckoutSessionCreateSubscriptionDataParams{
			TrialPeriodDays: stripe.Int64(req.TrialDays),
		}
	}

	session, err := StripeClient.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create checkout session: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"checkout_url": session.URL,
		"session_id":   session.ID,
	})
}

func GetCheckoutSession(c *gin.Context) {
	sessionID := c.Query("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id is required"})
		return
	}

	ctx := context.Background()

	// Max expand depth is 4: subscription.items.data.price = 4 levels
	params := &stripe.CheckoutSessionRetrieveParams{}
	params.AddExpand("subscription")
	params.AddExpand("subscription.items.data.price")

	session, err := StripeClient.V1CheckoutSessions.Retrieve(ctx, sessionID, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve session: " + err.Error()})
		return
	}

	response := gin.H{
		"status":         session.Status,
		"customer_email": session.CustomerEmail,
	}

	if session.Subscription != nil {
		sub := session.Subscription
		response["subscription_id"] = sub.ID
		response["subscription_status"] = sub.Status

		if len(sub.Items.Data) > 0 {
			item := sub.Items.Data[0]
			if item.Price != nil {
				response["unit_amount"] = item.Price.UnitAmount
				response["currency"] = item.Price.Currency
				if item.Price.Recurring != nil {
					response["interval"] = item.Price.Recurring.Interval
				}

				// Retrieve price with product separately to stay within 4-level expand limit
				priceParams := &stripe.PriceRetrieveParams{}
				priceParams.AddExpand("product")
				price, err := StripeClient.V1Prices.Retrieve(ctx, item.Price.ID, priceParams)
				if err == nil && price.Product != nil {
					response["product_name"] = price.Product.Name
				}
			}
		}
	}

	c.JSON(http.StatusOK, response)
}

func GetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"publishable_key": StripePublishableKey,
	})
}

func GetCustomerInfo(c *gin.Context) {
	email := c.Query("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email is required"})
		return
	}

	customer, err := models.GetCustomerByEmail(email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Customer not found"})
		return
	}

	ctx := context.Background()

	response := gin.H{
		"email":           customer.Email,
		"subscription_id": customer.StripeSubscriptionID,
		"price_id":        customer.PriceID,
		"status":          customer.Status,
	}

	if customer.StripeSubscriptionID != "" {
		subParams := &stripe.SubscriptionRetrieveParams{}
		subParams.AddExpand("items.data.price.product")
		sub, err := StripeClient.V1Subscriptions.Retrieve(ctx, customer.StripeSubscriptionID, subParams)
		if err == nil && len(sub.Items.Data) > 0 {
			item := sub.Items.Data[0]
			response["current_period_end"] = time.Unix(item.CurrentPeriodEnd, 0).Format(time.RFC3339)

			if item.Price != nil {
				response["unit_amount"] = item.Price.UnitAmount
				response["currency"] = item.Price.Currency
				if item.Price.Recurring != nil {
					response["interval"] = item.Price.Recurring.Interval
				}

				if item.Price.Product != nil {
					response["product_name"] = item.Price.Product.Name
					response["metadata"] = item.Price.Product.Metadata

					var features []string
					for _, f := range item.Price.Product.MarketingFeatures {
						features = append(features, f.Name)
					}
					response["marketing_features"] = features
				}
			}
		}
	}

	c.JSON(http.StatusOK, response)
}

type ChangeSubscriptionRequest struct {
	Email      string `json:"email" binding:"required"`
	NewPriceID string `json:"new_price_id" binding:"required"`
}

func UpgradeSubscription(c *gin.Context) {
	var req ChangeSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	customer, err := models.GetCustomerByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Customer not found"})
		return
	}

	ctx := context.Background()

	sub, err := StripeClient.V1Subscriptions.Retrieve(ctx, customer.StripeSubscriptionID, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve subscription: " + err.Error()})
		return
	}

	if len(sub.Items.Data) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Subscription has no items"})
		return
	}

	updateParams := &stripe.SubscriptionUpdateParams{
		Items: []*stripe.SubscriptionUpdateItemParams{
			{
				ID:    stripe.String(sub.Items.Data[0].ID),
				Price: stripe.String(req.NewPriceID),
			},
		},
		ProrationBehavior: stripe.String("create_prorations"),
	}

	updated, err := StripeClient.V1Subscriptions.Update(ctx, customer.StripeSubscriptionID, updateParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upgrade subscription: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"subscription_id": updated.ID,
		"status":          updated.Status,
		"price_id":        req.NewPriceID,
		"message":         "Subscription upgraded immediately",
	})
}

func DowngradeSubscription(c *gin.Context) {
	var req ChangeSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	customer, err := models.GetCustomerByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Customer not found"})
		return
	}

	ctx := context.Background()

	// Create a schedule from the existing subscription
	schedule, err := StripeClient.V1SubscriptionSchedules.Create(ctx, &stripe.SubscriptionScheduleCreateParams{
		FromSubscription: stripe.String(customer.StripeSubscriptionID),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create subscription schedule: " + err.Error()})
		return
	}

	// Get the current phase to preserve it, then add a new phase with the downgraded plan
	if len(schedule.Phases) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No phases found in schedule"})
		return
	}

	currentPhase := schedule.Phases[0]

	// Build the update: keep current phase as-is, add new phase with downgraded price
	updateParams := &stripe.SubscriptionScheduleUpdateParams{
		EndBehavior: stripe.String("release"),
		Phases: []*stripe.SubscriptionScheduleUpdatePhaseParams{
			{
				StartDate: stripe.Int64(currentPhase.StartDate),
				EndDate:   stripe.Int64(currentPhase.EndDate),
				Items: []*stripe.SubscriptionScheduleUpdatePhaseItemParams{
					{
						Price:    stripe.String(currentPhase.Items[0].Price.ID),
						Quantity: stripe.Int64(1),
					},
				},
			},
			{
				StartDate: stripe.Int64(currentPhase.EndDate),
				Items: []*stripe.SubscriptionScheduleUpdatePhaseItemParams{
					{
						Price:    stripe.String(req.NewPriceID),
						Quantity: stripe.Int64(1),
					},
				},
				ProrationBehavior: stripe.String("none"),
			},
		},
	}

	updatedSchedule, err := StripeClient.V1SubscriptionSchedules.Update(ctx, schedule.ID, updateParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to schedule downgrade: " + err.Error()})
		return
	}

	effectiveDate := time.Unix(currentPhase.EndDate, 0).Format(time.RFC3339)

	c.JSON(http.StatusOK, gin.H{
		"schedule_id":    updatedSchedule.ID,
		"new_price_id":   req.NewPriceID,
		"effective_date": effectiveDate,
		"message":        "Subscription will be downgraded on " + effectiveDate,
	})
}
