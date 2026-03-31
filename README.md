# Stripe Subscription App

A full-stack subscription management application built with Go (backend) and React (frontend), using Stripe for payment processing.

## Tech Stack

**Backend**
- Go with Gin framework
- PostgreSQL
- Stripe Go SDK v84

**Frontend**
- React 18
- Vite
- Stripe.js + React Stripe Elements
- React Router v6

---

## Features

- Browse subscription plans fetched from Stripe
- Two ways to subscribe:
  - **Checkout** — Stripe-hosted checkout page
  - **Pay with Card** — custom card form using Stripe Elements
- Free trial support (7, 14, or 30 days) on both checkout methods
- Subscription management dashboard (upgrade / downgrade)
- Webhook handling to keep database in sync with Stripe events
- PostgreSQL database with auto-created schema on startup

---

## Prerequisites

- Go 1.21+
- Node.js 18+
- PostgreSQL
- Stripe account
- Stripe CLI (for local webhook testing)

---

## Setup

### 1. Clone the repository

```bash
git clone https://github.com/RAVIGHARE/stripe-go.git
cd stripe-go
```

### 2. Configure environment variables

```bash
cp .env.example .env
```

Edit `.env` with your values:

```env
STRIPE_SECRET_KEY=sk_test_...
STRIPE_PUBLISHABLE_KEY=pk_test_...
STRIPE_WEBHOOK_SECRET=whsec_...
DATABASE_URL=postgres://user:password@localhost:5432/stripe_db?sslmode=disable
PORT=8080
```

Get your API keys from the [Stripe Dashboard](https://dashboard.stripe.com/apikeys).

### 3. Install backend dependencies

```bash
go mod tidy
```

### 4. Install frontend dependencies

```bash
cd frontend
npm install
cd ..
```

---

## Running Locally

Run each of the following in a separate terminal:

**Terminal 1 — Backend**
```bash
go run .
```
Server starts at `http://localhost:8080`

**Terminal 2 — Stripe CLI (webhook forwarding)**
```bash
stripe listen --forward-to http://localhost:8080/api/webhook
```
Copy the `whsec_...` secret printed and set it as `STRIPE_WEBHOOK_SECRET` in your `.env`, then restart the backend.

**Terminal 3 — Frontend**
```bash
cd frontend
npm run dev
```
App available at `http://localhost:5173`

