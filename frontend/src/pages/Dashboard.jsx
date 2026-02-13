import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";

const METADATA_LABELS = {
  plan_tier: "Plan Tier",
  max_courses: "Max Courses",
  max_downloads: "Downloads / Month",
  video_quality: "Video Quality",
  offline_access: "Offline Access",
  community_access: "Community Access",
  certificate: "Certificates",
  support_level: "Support Level",
  early_access: "Early Access",
  live_qa: "Live Q&A Sessions",
};

function Dashboard() {
  const navigate = useNavigate();
  const [customer, setCustomer] = useState(null);
  const [plans, setPlans] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [actionLoading, setActionLoading] = useState(null);
  const [message, setMessage] = useState("");

  const email = localStorage.getItem("user_email");

  useEffect(() => {
    if (!email) {
      navigate("/");
      return;
    }

    Promise.all([
      fetch(`/api/customer?email=${encodeURIComponent(email)}`).then((r) =>
        r.json()
      ),
      fetch("/api/plans").then((r) => r.json()),
    ])
      .then(([customerData, plansData]) => {
        if (customerData.error) {
          setError("No subscription found. Please subscribe first.");
          setLoading(false);
          return;
        }
        setCustomer(customerData);
        setPlans(plansData.plans || []);
        setLoading(false);
      })
      .catch(() => {
        setError("Failed to load dashboard data");
        setLoading(false);
      });
  }, [email, navigate]);

  const reload = () => {
    setLoading(true);
    setMessage("");
    fetch(`/api/customer?email=${encodeURIComponent(email)}`)
      .then((r) => r.json())
      .then((data) => {
        setCustomer(data);
        setLoading(false);
      });
  };

  const handleUpgrade = async (newPriceId) => {
    setActionLoading(newPriceId);
    setMessage("");
    try {
      const res = await fetch("/api/upgrade-subscription", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, new_price_id: newPriceId }),
      });
      const data = await res.json();
      if (!res.ok) {
        setError(data.error || "Upgrade failed");
        setActionLoading(null);
        return;
      }
      setMessage(data.message);
      setActionLoading(null);
      reload();
    } catch {
      setError("Failed to upgrade subscription");
      setActionLoading(null);
    }
  };

  const handleDowngrade = async (newPriceId) => {
    setActionLoading(newPriceId);
    setMessage("");
    try {
      const res = await fetch("/api/downgrade-subscription", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, new_price_id: newPriceId }),
      });
      const data = await res.json();
      if (!res.ok) {
        setError(data.error || "Downgrade failed");
        setActionLoading(null);
        return;
      }
      setMessage(data.message);
      setActionLoading(null);
    } catch {
      setError("Failed to downgrade subscription");
      setActionLoading(null);
    }
  };

  const formatPrice = (amount, currency) => {
    if (!amount) return "Free";
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: currency || "usd",
    }).format(amount / 100);
  };

  const formatDate = (dateStr) => {
    if (!dateStr) return "";
    return new Date(dateStr).toLocaleDateString("en-US", {
      year: "numeric",
      month: "long",
      day: "numeric",
    });
  };

  const getPlanAction = (plan) => {
    if (!customer) return null;
    if (plan.price_id === customer.price_id) return "current";
    if (plan.unit_amount > (customer.unit_amount || 0)) return "upgrade";
    return "downgrade";
  };

  if (loading) {
    return <div className="loading">Loading dashboard...</div>;
  }

  if (error && !customer) {
    return (
      <div className="result-page">
        <h1>Dashboard</h1>
        <p>{error}</p>
        <a href="/">Go to Plans</a>
      </div>
    );
  }

  return (
    <div className="container">
      <h1>Your Dashboard</h1>
      <p className="subtitle">{email}</p>

      {message && <div className="success-msg">{message}</div>}
      {error && <p className="error-msg">{error}</p>}

      {/* Current Plan Section */}
      <div className="dashboard-section">
        <h2>Current Plan</h2>
        <div className="current-plan-card">
          <div className="current-plan-header">
            <div>
              <h3>{customer.product_name || "Your Plan"}</h3>
              <span className={`status-badge status-${customer.status}`}>
                {customer.status}
              </span>
            </div>
            <div className="current-plan-price">
              <span className="plan-price">
                {formatPrice(customer.unit_amount, customer.currency)}
              </span>
              {customer.interval && (
                <span className="plan-interval">/{customer.interval}</span>
              )}
            </div>
          </div>

          {customer.current_period_end && (
            <p className="renewal-date">
              Next renewal: {formatDate(customer.current_period_end)}
            </p>
          )}

          {/* Metadata / Usage Limits */}
          {customer.metadata &&
            Object.keys(customer.metadata).length > 0 && (
              <div className="usage-limits">
                <h4>Your Plan Includes</h4>
                <div className="limits-grid">
                  {Object.entries(customer.metadata).map(([key, value]) => (
                    <div key={key} className="limit-item">
                      <span className="limit-label">
                        {METADATA_LABELS[key] || key}
                      </span>
                      <span className="limit-value">
                        {value === "true"
                          ? "Yes"
                          : value === "false"
                          ? "No"
                          : value}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            )}

          {/* Marketing Features */}
          {customer.marketing_features &&
            customer.marketing_features.length > 0 && (
              <div className="plan-features-section">
                <h4>Features</h4>
                <ul className="feature-list">
                  {customer.marketing_features.map((f, i) => (
                    <li key={i}>{f}</li>
                  ))}
                </ul>
              </div>
            )}
        </div>
      </div>

      {/* Change Plan Section */}
      <div className="dashboard-section">
        <h2>Change Plan</h2>
        <div className="plans-grid">
          {plans.map((plan) => {
            const action = getPlanAction(plan);
            return (
              <div
                key={plan.price_id}
                className={`plan-card ${
                  action === "current" ? "plan-card-current" : ""
                }`}
              >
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

                {plan.marketing_features &&
                  plan.marketing_features.length > 0 && (
                    <ul className="feature-list">
                      {plan.marketing_features.map((feature, i) => (
                        <li key={i}>{feature}</li>
                      ))}
                    </ul>
                  )}

                {action === "current" && (
                  <button className="subscribe-btn current-btn" disabled>
                    Current Plan
                  </button>
                )}
                {action === "upgrade" && (
                  <button
                    className="subscribe-btn upgrade-btn"
                    onClick={() => handleUpgrade(plan.price_id)}
                    disabled={actionLoading === plan.price_id}
                  >
                    {actionLoading === plan.price_id
                      ? "Upgrading..."
                      : "Upgrade"}
                  </button>
                )}
                {action === "downgrade" && (
                  <button
                    className="subscribe-btn downgrade-btn"
                    onClick={() => handleDowngrade(plan.price_id)}
                    disabled={actionLoading === plan.price_id}
                  >
                    {actionLoading === plan.price_id
                      ? "Scheduling..."
                      : "Downgrade"}
                  </button>
                )}
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}

export default Dashboard;
