import { useQuery } from "@tanstack/react-query";
import { api, type AuditEntry } from "../api";

export default function Audit() {
  const q = useQuery({ queryKey: ["audit"], queryFn: () => api<AuditEntry[]>("/api/v1/audit-logs") });
  if (q.isPending) return <p>Loading…</p>;
  if (q.isError) return <p role="alert" className="error">{q.error.message}</p>;
  return (
    <section className="page">
      <header className="page-header">
        <div><p className="eyebrow">Security</p><h1>Audit logs</h1></div>
      </header>
      <section className="panel">
        {q.data.length === 0 ? <p className="empty-text">No events recorded.</p> : (
          <div className="table-wrap"><table><thead><tr><th>Time</th><th>Action</th><th>Target</th><th>Actor</th></tr></thead>
            <tbody>{q.data.map((a) => (
              <tr key={a.id}><td>{new Date(a.created_at).toLocaleString()}</td><td><code>{a.action}</code></td>
                <td>{a.target_type}</td><td>{a.actor_user_id ?? "system"}</td></tr>
            ))}</tbody></table></div>
        )}
      </section>
    </section>
  );
}
