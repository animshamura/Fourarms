import { useQuery } from "@tanstack/react-query";
import { api, type AuditEntry } from "../api";
import { useState } from "react";

export default function Audit() {
  const [search, setSearch] = useState("");
  const [category, setCategory] = useState("");

  const q = useQuery({ queryKey: ["audit"], queryFn: () => api<AuditEntry[]>("/api/v1/audit-logs") });
  if (q.isPending) return <p>Loading…</p>;
  if (q.isError) return <p role="alert" className="error">{q.error.message}</p>;
  const filteredData = q.data.filter((entry) =>
    entry.action.toLowerCase().includes(search.toLowerCase()) &&
    (!category || entry.action === category)
  );
  return (
    <section className="page">
      <header className="page-header">
        <div><p className="eyebrow">Security</p><h1>Audit logs</h1></div>
      </header>
      <section className="panel">
        <div className="filter-bar">
          <div className="filters">
            <input
              type="text"
              placeholder="Search by action"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
            <select
              value={category}
              onChange={(e) => setCategory(e.target.value)}
            >
              <option value="">All actions</option>
              {[...new Set(q.data.map((entry) => entry.action))].map((action) => (
                <option key={action} value={action}>{action}</option>
              ))}
            </select>
          </div>
          <div className="filter-count">
            {filteredData.length} event{filteredData.length !== 1 && "s"} found
          </div>
        </div>
        {filteredData.length === 0 ? <p className="empty-text">No events recorded.</p> : (
          <div className="table-wrap"><table><thead><tr><th>Time</th><th>Action</th><th>Target</th><th>Actor</th></tr></thead>
            <tbody>{filteredData.map((a) => (
              <tr key={a.id}><td>{new Date(a.created_at).toLocaleString()}</td><td><code>{a.action}</code></td>
                <td>{a.target_type}</td><td>{a.actor_user_id ?? "system"}</td></tr>
            ))}</tbody></table></div>
        )}
      </section>
    </section>
  );
}
