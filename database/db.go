package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect(databaseURL string) {
	var err error
	DB, err = sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	createTable()
	log.Println("Database connected successfully")
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS customers (
		id SERIAL PRIMARY KEY,
		stripe_customer_id VARCHAR(255) UNIQUE NOT NULL,
		email VARCHAR(255),
		stripe_subscription_id VARCHAR(255),
		price_id VARCHAR(255),
		status VARCHAR(50),
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);`

	if _, err := DB.Exec(query); err != nil {
		log.Fatal("Failed to create customers table:", err)
	}

	indexQuery := `CREATE UNIQUE INDEX IF NOT EXISTS idx_customers_email ON customers(email) WHERE email != '';`
	if _, err := DB.Exec(indexQuery); err != nil {
		log.Fatal("Failed to create email index:", err)
	}
}
