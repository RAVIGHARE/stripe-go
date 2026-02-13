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
		email = CASE WHEN EXCLUDED.email != '' THEN EXCLUDED.email ELSE customers.email END,
		stripe_subscription_id = CASE WHEN EXCLUDED.stripe_subscription_id != '' THEN EXCLUDED.stripe_subscription_id ELSE customers.stripe_subscription_id END,
		price_id = CASE WHEN EXCLUDED.price_id != '' THEN EXCLUDED.price_id ELSE customers.price_id END,
		status = CASE WHEN EXCLUDED.status != '' THEN EXCLUDED.status ELSE customers.status END,
		updated_at = NOW();`

	_, err := database.DB.Exec(query, stripeCustomerID, email, subscriptionID, priceID, status)
	return err
}

func UpdateSubscriptionStatus(subscriptionID, status string) error {
	query := `UPDATE customers SET status = $1, updated_at = NOW() WHERE stripe_subscription_id = $2;`
	_, err := database.DB.Exec(query, status, subscriptionID)
	return err
}

func GetCustomerByEmail(email string) (*Customer, error) {
	var c Customer
	query := `SELECT id, stripe_customer_id, email, stripe_subscription_id, price_id, status, created_at, updated_at
	           FROM customers WHERE LOWER(email) = LOWER($1);`
	err := database.DB.QueryRow(query, email).Scan(
		&c.ID, &c.StripeCustomerID, &c.Email, &c.StripeSubscriptionID,
		&c.PriceID, &c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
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
