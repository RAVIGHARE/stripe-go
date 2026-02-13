import { Link } from "react-router-dom";

function Cancel() {
  return (
    <div className="result-page">
      <h1>Payment Cancelled</h1>
      <p>Your payment was cancelled. No charges were made.</p>
      <Link to="/">Back to Plans</Link>
    </div>
  );
}

export default Cancel;
