import { useMemo } from "react";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { api, type AuditEntry, type Department, type Employee, type Me } from "../api";

export default function Dashboard() {
  const me = useQuery({ queryKey: ["me"], queryFn: () => api<Me>("/api/v1/me") });
  const perms = useQuery({ queryKey: ["perms"], queryFn: () => api<string[]>("/api/v1/me/permissions") });
  const permissions = perms.data ?? [];

  const departments = useQuery({
    queryKey: ["departments"],
    queryFn: () => api<Department[]>("/api/v1/departments"),
    enabled: permissions.includes("department:read"),
  });
  const employees = useQuery({
    queryKey: ["employees"],
    queryFn: () => api<Employee[]>("/api/v1/employees"),
    enabled: permissions.includes("employee:read"),
  });
  const audit = useQuery({
    queryKey: ["audit"],
    queryFn: () => api<AuditEntry[]>("/api/v1/audit-logs"),
    enabled: permissions.includes("audit:read"),
  });

  const departmentNames = useMemo(() => {
    const map = new Map((departments.data ?? []).map((d) => [d.id, d.name]));
    return map;
  }, [departments.data]);

  const departmentRows = useMemo(() => {
    const counts = new Map<string, number>();
    (employees.data ?? []).forEach((employee) => {
      const key = employee.department_id ?? "unassigned";
      counts.set(key, (counts.get(key) ?? 0) + 1);
    });
    return (departments.data ?? []).map((department) => ({
      name: department.name,
      count: counts.get(department.id) ?? 0,
    })).concat(counts.has("unassigned") ? [{ name: "Unassigned", count: counts.get("unassigned") ?? 0 }] : []);
  }, [departments.data, employees.data]);

  const maxDepartmentCount = Math.max(1, ...departmentRows.map((row) => row.count));

  if (me.isPending) return <p>Loading…</p>;
  if (me.isError) return <p role="alert" className="error">Could not load your profile.</p>;

  const firstName = me.data.full_name.split(" ")[0];
  const today = new Intl.DateTimeFormat(undefined, { weekday: "long", month: "long", day: "numeric" }).format(new Date());

  return (
    <section className="page dashboard-page">
      <header className="page-header dashboard-header">
        <div>
          <p className="eyebrow">Workspace overview</p>
          <h1>Good to see you, {firstName}</h1>
          <p className="page-subtitle">{today} · A live view of your organization.</p>
        </div>
        <div className="avatar" title={me.data.email}>{me.data.full_name.slice(0, 1).toUpperCase()}</div>
      </header>

      <div className="dashboard-grid dashboard-stats">
        <article className="stat-card status-card">
          <div className="stat-card-top"><p>Workspace status</p><span className="card-index">01</span></div>
          <strong>Active</strong>
          <span className="status-dot">All systems ready</span>
        </article>
        <article className="stat-card">
          <div className="stat-card-top"><p>Departments</p><span className="card-index">02</span></div>
          <strong>{departments.data?.length ?? "—"}</strong>
          <span>{departments.data ? "Organization units" : "Access-controlled"}</span>
        </article>
        <article className="stat-card">
          <div className="stat-card-top"><p>Employees</p><span className="card-index">03</span></div>
          <strong>{employees.data?.length ?? "—"}</strong>
          <span>{employees.data ? "People on record" : "Access-controlled"}</span>
        </article>
      </div>

      <div className="dashboard-columns">
        <section className="panel coverage-panel">
          <div className="panel-heading">
            <div><p className="eyebrow">People distribution</p><h2>Department coverage</h2></div>
            {permissions.includes("department:read") && (
              <Link className="text-link" to="/departments">Manage units →</Link>
            )}
          </div>
          {!permissions.includes("employee:read") ? (
            <p className="empty-text">Employee analytics require employee access.</p>
          ) : departmentRows.length === 0 ? (
            <p className="empty-text">Add a department or employee to begin tracking coverage.</p>
          ) : (
            <div className="coverage-list">
              {departmentRows.map((row) => (
                <div className="coverage-row" key={row.name}>
                  <div><span>{row.name}</span><strong>{row.count}</strong></div>
                  <div className="coverage-track"><span style={{ width: `${(row.count / maxDepartmentCount) * 100}%` }} /></div>
                </div>
              ))}
            </div>
          )}
        </section>

        <aside className="panel quick-panel">
          <div className="panel-heading"><div><p className="eyebrow">Shortcuts</p><h2>Quick actions</h2></div></div>
          <div className="quick-actions">
            {permissions.includes("department:write") && <Link to="/departments"><span>＋</span><div><strong>Add department</strong><small>Create an organization unit</small></div></Link>}
            {permissions.includes("employee:write") && <Link to="/employees"><span>＋</span><div><strong>Add employee</strong><small>Create a people record</small></div></Link>}
            {permissions.includes("audit:read") && <Link to="/audit"><span>⌁</span><div><strong>Review audit log</strong><small>Inspect workspace activity</small></div></Link>}
            {!permissions.some((p) => p.includes("write") || p === "audit:read") && <p className="empty-text">No actions available for this role.</p>}
          </div>
        </aside>
      </div>

      <section className="panel activity-panel">
        <div className="panel-heading">
          <div><p className="eyebrow">Security</p><h2>Recent activity</h2></div>
          {permissions.includes("audit:read") && <Link className="text-link" to="/audit">View all →</Link>}
        </div>
        {!permissions.includes("audit:read") ? (
          <p className="empty-text">Audit access is not available for this role.</p>
        ) : audit.isPending ? <p>Loading activity…</p> : audit.isError ? <p role="alert" className="error">Could not load recent activity.</p> : audit.data?.length ? (
          <div className="activity-list">
            {audit.data.slice(0, 5).map((entry) => (
              <article key={entry.id}>
                <span className="activity-icon">{entry.action.includes("created") ? "＋" : entry.action.includes("login") ? "↗" : "•"}</span>
                <div><strong>{entry.action.replaceAll(".", " · ")}</strong><p>{entry.target_type}{departmentNames.size ? ` · ${entry.target_id.slice(0, 8)}` : ""}</p></div>
                <time>{new Date(entry.created_at).toLocaleString(undefined, { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" })}</time>
              </article>
            ))}
          </div>
        ) : <p className="empty-text">No events recorded yet.</p>}
      </section>

      <section className="panel permissions-panel">
        <div className="panel-heading">
          <div><p className="eyebrow">Access & security</p><h2>Your permissions</h2></div>
          <span className="access-count">{permissions.length} total</span>
        </div>
        {permissions.length ? (
          <div className="permission-list">{permissions.map((permission) => <span key={permission}>{permission.replaceAll(":", " · ")}</span>)}</div>
        ) : <p className="empty-text">No permissions assigned.</p>}
      </section>
    </section>
  );
}
