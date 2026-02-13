import { useState, useEffect } from "react";

function Plans() {
  const [plans, setPlans] = useState([]);
  const [email, setEmail] = useState("");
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
        body: JSON.stringify({ email, price_id: priceId }),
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
      </div>

      <div className="plans-grid">
        {plans.map((plan) => (
          <div key={plan.price_id} className="plan-card">
            {plan.metadata?.plan_tier && (
              <span className="plan-badge">{plan.metadata.plan_tier}</span>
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
              {subscribing === plan.price_id
                ? "Redirecting..."
                : plan.unit_amount === 0
                ? "Get Started Free"
                : "Subscribe"}
            </button>
          </div>
        ))}
      </div>

      {error && <p className="error-msg">{error}</p>}
    </div>
  );
}

export default Plans;
