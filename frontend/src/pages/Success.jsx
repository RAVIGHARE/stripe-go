import { Link } from "react-router-dom";

function Success() {
  return (
    <div className="result-page">
      <h1>Subscription Successful!</h1>
      <p>Thank you for subscribing. Your subscription is now active.</p>
      <Link to="/dashboard">Go to Dashboard</Link>
    </div>
  );
}

export default Success;
