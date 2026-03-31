import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";

const TRIAL_OPTIONS = [
  { label: "No trial", value: 0 },
  { label: "7-day free trial", value: 7 },
  { label: "14-day free trial", value: 14 },
  { label: "30-day free trial", value: 30 },
];

function Plans() {
  const navigate = useNavigate();
  const [plans, setPlans] = useState([]);
  const [email, setEmail] = useState("");
  const [trialDays, setTrialDays] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [subscribing, setSubscribing] = useState(null);

  useEffect(() => {
    fetch("/api/plans")
      .then((res) => res.json())
      .then((data) => {
        setPlans(data.plans || []);
        setLoading(false);
      })
      .catch(() => {
        setError("Failed to load plans");
        setLoading(false);
      });
  }, []);

  const handleSubscribe = async (priceId) => {
    if (!email) {
      setError("Please enter your email address");
      return;
    }

    setError("");
    setSubscribing(priceId);

    try {
      const res = await fetch("/api/create-checkout-session", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, price_id: priceId, trial_days: trialDays }),
      });

      const data = await res.json();

      if (!res.ok) {
        setError(data.error || "Something went wrong");
        setSubscribing(null);
        return;
      }

      localStorage.setItem("user_email", email);
      window.location.href = data.checkout_url;
    } catch {
      setError("Failed to create checkout session");
      setSubscribing(null);
    }
  };

  const formatPrice = (amount, currency) => {
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: currency,
    }).format(amount / 100);
  };

  const checkoutLabel = (plan) => {
    if (subscribing === plan.price_id) return "Redirecting...";
    if (plan.unit_amount === 0) return "Get Started Free";
    if (trialDays > 0) return `Start ${trialDays}-Day Free Trial`;
    return "Checkout";
  };

  const cardLabel = () => {
    if (trialDays > 0) return `Try Free for ${trialDays} Days`;
    return "Pay with Card";
  };

  if (loading) {
    return <div className="loading">Loading plans...</div>;
  }

  return (
    <div className="container">
      <h1>Choose Your Plan</h1>
      <p className="subtitle">Select a subscription plan to get started</p>

      <div className="email-section">
        <input
          type="email"
          placeholder="Enter your email address"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <div className="trial-selector">
          <label>Free trial:</label>
          <select
            value={trialDays}
            onChange={(e) => setTrialDays(Number(e.target.value))}
          >
            {TRIAL_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
        </div>
      </div>

      {trialDays > 0 && (
        <p className="trial-banner">
          🎉 {trialDays}-day free trial — no charge until trial ends
        </p>
      )}

      <div className="plans-grid">
        {plans.map((plan) => (
          <div key={plan.price_id} className="plan-card">
            {plan.metadata?.plan_tier && (
              <span className="plan-badge">{plan.metadata.plan_tier}</span>
            )}
            {trialDays > 0 && plan.unit_amount > 0 && (
              <span className="trial-badge">{trialDays} days free</span>
            )}
            <h3>{plan.product_name || "Plan"}</h3>
            <div className="plan-price">
              {plan.unit_amount === 0
                ? "Free"
                : formatPrice(plan.unit_amount, plan.currency)}
            </div>
            <div className="plan-interval">per {plan.interval}</div>
            {plan.marketing_features && plan.marketing_features.length > 0 && (
              <ul className="feature-list">
                {plan.marketing_features.map((feature, i) => (
                  <li key={i}>{feature}</li>
                ))}
              </ul>
            )}
            <button
              className="subscribe-btn"
              onClick={() => handleSubscribe(plan.price_id)}
              disabled={subscribing === plan.price_id}
            >
              {checkoutLabel(plan)}
            </button>
            {plan.unit_amount > 0 && (
              <button
                className="subscribe-btn card-btn"
                onClick={() => {
                  if (!email) {
                    setError("Please enter your email address");
                    return;
                  }
                  setError("");
                  navigate(
                    `/subscribe?price_id=${plan.price_id}&email=${encodeURIComponent(email)}&trial_days=${trialDays}`
                  );
                }}
              >
                {cardLabel()}
              </button>
            )}
          </div>
        ))}
      </div>

      {error && <p className="error-msg">{error}</p>}
    </div>
  );
}

export default Plans;
