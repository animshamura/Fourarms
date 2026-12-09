import { useQuery } from "@tanstack/react-query";
import { api, type Me } from "../api";

export default function Dashboard() {
  const me = useQuery({ queryKey: ["me"], queryFn: () => api<Me>("/api/v1/me") });
  const perms = useQuery({ queryKey: ["perms"], queryFn: () => api<string[]>("/api/v1/me/permissions") });
  if (me.isPending) return <p>Loading…</p>;
  if (me.isError) return <p role="alert" className="error">Could not load your profile.</p>;
  return (
    <section className="page">
      <header className="page-header">
        <div>
          <p className="eyebrow">Overview</p>
          <h1>Good to see you, {me.data.full_name.split(" ")[0]}</h1>
          <p className="page-subtitle">A clear view of your workspace and access.</p>
        </div>
        <div className="avatar" title={me.data.email}>{me.data.full_name.slice(0, 1).toUpperCase()}</div>
      </header>
      <div className="dashboard-grid">
        <article className="stat-card status-card">
          <div className="stat-card-top">
            <p>Workspace status</p>
            <span className="card-index">01</span>
          </div>
          <strong>Active</strong>
          <span className="status-dot">All systems ready</span>
        </article>
        <article className="stat-card permissions-card">
          <div className="stat-card-top">
            <p>Permissions</p>
            <span className="card-index">02</span>
          </div>
          <strong>{perms.data?.length ?? 0}</strong>
          <span>Assigned access</span>
        </article>
        <article className="profile-card">
          <div className="profile-card-top">
            <p className="eyebrow">Signed in as</p>
            <span className="profile-mini-avatar">{me.data.full_name.slice(0, 1).toUpperCase()}</span>
          </div>
          <h2>{me.data.full_name}</h2>
          <p>{me.data.email}</p>
          <span className="profile-caption">FOUR ARMS MEMBER</span>
        </article>
      </div>
      <section className="panel">
        <div className="panel-heading">
          <div><p className="eyebrow">Access & security</p><h2>Your permissions</h2></div>
          <span className="access-count">{perms.data?.length ?? 0} total</span>
        </div>
        {perms.data?.length ? (
          <div className="permission-list">{perms.data.map((p) => <span key={p}>{p.replaceAll(":", " · ")}</span>)}</div>
        ) : <p className="empty-text">No permissions assigned.</p>}
      </section>
    </section>
  );
}
