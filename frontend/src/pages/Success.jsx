import { useEffect, useState } from "react";
import { useSearchParams, Link } from "react-router-dom";

function Success() {
  const [searchParams] = useSearchParams();
  const [session, setSession] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const sessionId = searchParams.get("session_id");

  useEffect(() => {
    if (!sessionId) {
      setLoading(false);
      return;
    }

    fetch(`/api/checkout-session?session_id=${sessionId}`)
      .then((res) => res.json())
      .then((data) => {
        if (data.error) {
          setError(data.error);
        } else {
          setSession(data);
          if (data.customer_email) {
            localStorage.setItem("user_email", data.customer_email);
          }
        }
        setLoading(false);
      })
      .catch(() => {
        setError("Failed to verify session");
        setLoading(false);
      });
  }, [sessionId]);

  const formatPrice = (amount, currency) => {
    if (!amount) return "Free";
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: currency || "usd",
    }).format(amount / 100);
  };

  if (loading) {
    return <div className="loading">Confirming your subscription...</div>;
  }

  return (
    <div className="result-page">
      <div className="success-icon">✓</div>
      <h1>Subscription Confirmed!</h1>

      {session ? (
        <div className="session-details">
          {session.product_name && (
            <p className="session-plan">
              <strong>{session.product_name}</strong>
            </p>
          )}
          {session.unit_amount !== undefined && (
            <p className="session-price">
              {formatPrice(session.unit_amount, session.currency)}
              {session.interval && (
                <span className="session-interval"> / {session.interval}</span>
              )}
            </p>
          )}
          {session.customer_email && (
            <p className="session-email">Confirmation sent to {session.customer_email}</p>
          )}
          <p className="session-status">
            Status:{" "}
            <span className={`status-badge status-${session.subscription_status}`}>
              {session.subscription_status}
            </span>
          </p>
        </div>
      ) : (
        <p>Thank you for subscribing. Your subscription is now active.</p>
      )}

      {error && <p className="error-msg">{error}</p>}

      <Link to="/dashboard" className="dashboard-link">
        Go to Dashboard
      </Link>
    </div>
  );
}

export default Success;
