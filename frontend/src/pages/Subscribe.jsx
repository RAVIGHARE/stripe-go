import { useState, useEffect } from "react";
import { useSearchParams, useNavigate } from "react-router-dom";
import { loadStripe } from "@stripe/stripe-js";
import {
  Elements,
  CardElement,
  useStripe,
  useElements,
} from "@stripe/react-stripe-js";

// Inner form — must be inside <Elements>
function CardSubscribeForm({ email, setEmail, priceId, trialDays, onSuccess }) {
  const stripe = useStripe();
  const elements = useElements();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!stripe || !elements) return;

    if (!email) {
      setError("Please enter your email address");
      return;
    }

    setError("");
    setLoading(true);

    // Step 1: Create a PaymentMethod from the card element
    const cardElement = elements.getElement(CardElement);
    const { paymentMethod, error: pmError } = await stripe.createPaymentMethod({
      type: "card",
      card: cardElement,
      billing_details: { email },
    });

    if (pmError) {
      setError(pmError.message);
      setLoading(false);
      return;
    }

    // Step 2: Send to backend — creates customer + subscription
    let data;
    try {
      const res = await fetch("/api/subscribe", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          email,
          price_id: priceId,
          payment_method_id: paymentMethod.id,
          trial_days: trialDays,
        }),
      });
      data = await res.json();
      if (!res.ok) {
        setError(data.error || "Failed to create subscription");
        setLoading(false);
        return;
      }
    } catch {
      setError("Network error. Please try again.");
      setLoading(false);
      return;
    }

    // Step 3: Confirm the payment using the client_secret from the invoice
    if (data.client_secret) {
      const { error: confirmError } = await stripe.confirmCardPayment(
        data.client_secret,
        {
          payment_method: paymentMethod.id,
        }
      );

      if (confirmError) {
        setError(confirmError.message);
        setLoading(false);
        return;
      }
    }

    // Step 4: Success
    localStorage.setItem("user_email", email);
    onSuccess();
  };

  return (
    <form onSubmit={handleSubmit} className="card-form">
      <div className="form-group">
        <label>Email address</label>
        <input
          type="email"
          placeholder="you@example.com"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          required
        />
      </div>

      <div className="form-group">
        <label>Card details</label>
        <div className="card-element-wrapper">
          <CardElement
            options={{
              style: {
                base: {
                  fontSize: "16px",
                  color: "#333",
                  fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
                  "::placeholder": { color: "#aab7c4" },
                },
                invalid: { color: "#e53e3e" },
              },
            }}
          />
        </div>
      </div>

      {error && <p className="error-msg">{error}</p>}

      <button
        type="submit"
        className="subscribe-btn"
        disabled={!stripe || loading}
      >
        {loading ? "Processing..." : "Subscribe Now"}
      </button>
    </form>
  );
}

// Outer page — loads Stripe and fetches plan details
function Subscribe() {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const priceId = searchParams.get("price_id");
  const trialDays = Number(searchParams.get("trial_days") || 0);
  const [email, setEmail] = useState(searchParams.get("email") || "");
  const [stripePromise, setStripePromise] = useState(null);
  const [plan, setPlan] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!priceId) {
      navigate("/");
      return;
    }

    Promise.all([
      fetch("/api/config").then((r) => r.json()),
      fetch("/api/plans").then((r) => r.json()),
    ]).then(([config, plansData]) => {
      setStripePromise(loadStripe(config.publishable_key));
      const matched = (plansData.plans || []).find(
        (p) => p.price_id === priceId
      );
      setPlan(matched || null);
      setLoading(false);
    });
  }, [priceId, navigate]);

  const handleSuccess = () => {
    navigate("/success");
  };

  const formatPrice = (amount, currency) => {
    if (!amount) return "Free";
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: currency || "usd",
    }).format(amount / 100);
  };

  if (loading) {
    return <div className="loading">Loading...</div>;
  }

  return (
    <div className="container">
      <h1>Complete Your Subscription</h1>

      {plan && (
        <div className="subscribe-plan-summary">
          <h3>{plan.product_name}</h3>
          <div className="plan-price">
            {formatPrice(plan.unit_amount, plan.currency)}
          </div>
          <div className="plan-interval">per {plan.interval}</div>
          {trialDays > 0 && (
            <p className="trial-note">
              🎉 {trialDays}-day free trial — your card won't be charged until{" "}
              {new Date(
                Date.now() + trialDays * 24 * 60 * 60 * 1000
              ).toLocaleDateString("en-US", {
                month: "long",
                day: "numeric",
                year: "numeric",
              })}
            </p>
          )}
        </div>
      )}

      {stripePromise && (
        <div className="card-form-wrapper">
          <Elements stripe={stripePromise}>
            <CardSubscribeForm
              email={email}
              setEmail={setEmail}
              priceId={priceId}
              trialDays={trialDays}
              onSuccess={handleSuccess}
            />
          </Elements>
        </div>
      )}

      <p className="back-link">
        <a href="/">← Back to Plans</a>
      </p>
    </div>
  );
}

export default Subscribe;
