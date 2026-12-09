import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { useAuth } from "../auth";

export default function Register() {
  const { register } = useAuth();
  const [v, setV] = useState({ organization_name: "", organization_slug: "", full_name: "", email: "", password: "" });
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const set = (k: keyof typeof v) => (e: { target: { value: string } }) => setV({ ...v, [k]: e.target.value });

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true); setError(null);
    try { await register(v); }
    catch (err) { setError(err instanceof Error ? err.message : "Registration failed"); }
    finally { setBusy(false); }
  }
  return (
    <div className="auth-page register-page">
      <div className="auth-main">
        <div className="auth-brand">
          <div className="brand-mark">F</div>
          <span>Four Arms</span>
        </div>
        <section className="auth-card">
          <p className="eyebrow">Get started</p>
          <h1>Create your organization</h1>
          <p className="auth-lead">Set up a workspace for your team.</p>
          <form onSubmit={submit}>
            <label>Organization name<input value={v.organization_name} onChange={set("organization_name")} required minLength={2} maxLength={200} placeholder="Acme Corporation" /></label>
            <label>Organization ID
              <input value={v.organization_slug} onChange={set("organization_slug")} required pattern="[a-z0-9\-]{2,100}" placeholder="acme-corporation" /></label>
            <label>Your name<input value={v.full_name} onChange={set("full_name")} required maxLength={200} placeholder="Full name" /></label>
            <label>Email<input type="email" value={v.email} onChange={set("email")} required placeholder="you@company.com" /></label>
            <label>Password (12+ characters)<input type="password" value={v.password} onChange={set("password")} required minLength={12} maxLength={128} autoComplete="new-password" placeholder="Create a strong password" /></label>
            {error && <p role="alert" className="error">{error}</p>}
            <button className="primary-button" disabled={busy}>{busy ? "Creating…" : "Create organization"} <span aria-hidden="true">→</span></button>
          </form>
          <p className="auth-switch">Already registered? <Link to="/login">Sign in</Link></p>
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
