import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type Department } from "../api";

export default function Departments() {
  const qc = useQueryClient();
  const [name, setName] = useState("");
  const list = useQuery({ queryKey: ["departments"], queryFn: () => api<Department[]>("/api/v1/departments") });
  const create = useMutation({
    mutationFn: (n: string) => api<Department>("/api/v1/departments", { body: { name: n } }),
    onSuccess: () => { setName(""); void qc.invalidateQueries({ queryKey: ["departments"] }); },
  });
  const submit = (e: FormEvent) => { e.preventDefault(); create.mutate(name.trim()); };
  return (
    <section className="page">
      <header className="page-header">
        <div><p className="eyebrow">Organization</p><h1>Departments</h1></div>
      </header>
      <section className="panel">
        <form className="content-form" onSubmit={submit}>
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="New department name" required maxLength={200} aria-label="Department name" />
          <button disabled={create.isPending}>{create.isPending ? "Adding…" : "Add department"}</button>
        </form>
        {create.isError && <p role="alert" className="error">{create.error.message}</p>}
        {list.isPending && <p>Loading…</p>}
        {list.isError && <p role="alert" className="error">{list.error.message}</p>}
        {list.data && (list.data.length === 0 ? <p className="empty-text">No departments yet.</p> : (
          <div className="permission-list">{list.data.map((d) => <span key={d.id}>{d.name}</span>)}</div>
        ))}
      </section>
    </section>
  );
}
