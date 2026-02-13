package models

import (
	"stripe-go/database"
	"time"
)

type Customer struct {
	ID                   int       `json:"id"`
	StripeCustomerID     string    `json:"stripe_customer_id"`
	Email                string    `json:"email"`
	StripeSubscriptionID string    `json:"stripe_subscription_id"`
	PriceID              string    `json:"price_id"`
	Status               string    `json:"status"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func UpsertCustomer(stripeCustomerID, email, subscriptionID, priceID, status string) error {
	query := `
	INSERT INTO customers (stripe_customer_id, email, stripe_subscription_id, price_id, status, updated_at)
	VALUES ($1, $2, $3, $4, $5, NOW())
	ON CONFLICT (stripe_customer_id)
	DO UPDATE SET
		email = EXCLUDED.email,
		stripe_subscription_id = EXCLUDED.stripe_subscription_id,
		price_id = EXCLUDED.price_id,
		status = EXCLUDED.status,
		updated_at = NOW();`

	_, err := database.DB.Exec(query, stripeCustomerID, email, subscriptionID, priceID, status)
	return err
}

func UpdateSubscriptionStatus(subscriptionID, status string) error {
	query := `UPDATE customers SET status = $1, updated_at = NOW() WHERE stripe_subscription_id = $2;`
	_, err := database.DB.Exec(query, status, subscriptionID)
	return err
}

func GetCustomerByStripeID(stripeCustomerID string) (*Customer, error) {
	var c Customer
	query := `SELECT id, stripe_customer_id, email, stripe_subscription_id, price_id, status, created_at, updated_at
	           FROM customers WHERE stripe_customer_id = $1;`
	err := database.DB.QueryRow(query, stripeCustomerID).Scan(
		&c.ID, &c.StripeCustomerID, &c.Email, &c.StripeSubscriptionID,
		&c.PriceID, &c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}
