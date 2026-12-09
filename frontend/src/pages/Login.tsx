import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { useAuth } from "../auth";

export default function Login() {
  const { login } = useAuth();
  const [org, setOrg] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true); setError(null);
    try { await login(org.trim(), email.trim(), password); }
    catch (err) { setError(err instanceof Error ? err.message : "Login failed"); }
    finally { setBusy(false); }
  }
  return (
    <div className="auth-page">
      <div className="auth-main">
        <div className="auth-brand">
          <div className="brand-mark">F</div>
          <span>Four Arms</span>
        </div>
        <section className="auth-card">
          <p className="eyebrow">Welcome back</p>
          <h1>Sign in to your workspace</h1>
          <p className="auth-lead">Enter your details to continue.</p>
          <form onSubmit={submit}>
            <label>Organization<input value={org} onChange={(e) => setOrg(e.target.value)} required autoComplete="organization" placeholder="Your organization" /></label>
            <label>Email<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="username" placeholder="you@company.com" /></label>
            <label>Password<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required autoComplete="current-password" placeholder="Enter your password" /></label>
            {error && <p role="alert" className="error">{error}</p>}
            <button className="primary-button" disabled={busy}>{busy ? "Signing in…" : "Sign in"} <span aria-hidden="true">→</span></button>
          </form>
          <p className="auth-switch">New to Four Arms? <Link to="/register">Create an organization</Link></p>
        </section>
      </div>
      <div className="auth-art" aria-hidden="true">
        <div className="art-glow" />
        <div className="art-content">
          <div className="art-kicker"><span /> A MORE CONNECTED WORKSPACE</div>
          <div className="art-visual">
            <div className="workspace-preview">
              <div className="preview-top">
                <div className="preview-brand-mark">F</div>
                <div><span className="preview-overline">YOUR WORKSPACE</span><strong>Organization overview</strong></div>
                <span className="preview-live"><i /> LIVE</span>
              </div>
              <div className="preview-metrics">
                <div><span>TEAM MEMBERS</span><strong>24</strong></div>
                <div><span>DEPARTMENTS</span><strong>06</strong></div>
              </div>
              <div className="preview-chart">
                <div className="chart-label"><span>Team activity</span><strong>+18.6%</strong></div>
                <div className="chart-bars"><i /><i /><i /><i /><i /><i /><i /><i /><i /><i /><i /><i /></div>
              </div>
            </div>
          </div>
          <h2>Bring your team’s work into focus.</h2>
          <p>One considered space for your people, operations, and organizational insight.</p>
          <div className="art-footer"><span>FOUR ARMS</span><span>BUILT FOR BETTER WORK</span></div>
        </div>
      </div>
    </div>
  );
}
