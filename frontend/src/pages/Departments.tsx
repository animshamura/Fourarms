import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type Department } from "../api";

export default function Departments() {
  const qc = useQueryClient();
  const [name, setName] = useState("");
  const [editing, setEditing] = useState<Department | null>(null);
  const list = useQuery({ queryKey: ["departments"], queryFn: () => api<Department[]>("/api/v1/departments") });
  const refresh = () => void qc.invalidateQueries({ queryKey: ["departments"] });
  const create = useMutation({ mutationFn: (n: string) => api<Department>("/api/v1/departments", { body: { name: n } }), onSuccess: () => { setName(""); refresh(); } });
  const update = useMutation({ mutationFn: (d: Department) => api<Department>(`/api/v1/departments/${d.id}`, { method: "PATCH", body: { name: d.name } }), onSuccess: () => { setEditing(null); refresh(); } });
  const remove = useMutation({ mutationFn: (id: string) => api<void>(`/api/v1/departments/${id}`, { method: "DELETE" }), onSuccess: refresh });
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
        {(create.isError || update.isError || remove.isError) && <p role="alert" className="error">{(create.error ?? update.error ?? remove.error)?.message}</p>}
        {list.isPending && <p>Loading…</p>}
        {list.isError && <p role="alert" className="error">{list.error.message}</p>}
        {list.data && (list.data.length === 0 ? <p className="empty-text">No departments yet.</p> : (
          <div className="permission-list">{list.data.map((d) => editing?.id === d.id ? (
            <span key={d.id}>
              <input aria-label="Edit department name" value={editing.name} onChange={(e) => setEditing({...editing, name: e.target.value})} />
              <button onClick={() => update.mutate(editing)}>Save</button>
              <button className="secondary" onClick={() => setEditing(null)}>Cancel</button>
            </span>
          ) : (
            <span key={d.id}>
              {d.name}
              <button onClick={() => setEditing(d)}>Edit</button>
              <button className="danger" onClick={() => confirm("Delete this department?") && remove.mutate(d.id)}>Delete</button>
            </span>
          ))}</div>
        ))}
      </section>
    </section>
  );
}
