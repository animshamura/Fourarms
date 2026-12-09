import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type Department, type Employee } from "../api";

export default function Employees() {
  const qc = useQueryClient();
  const [fullName, setFullName] = useState("");
  const [title, setTitle] = useState("");
  const [dept, setDept] = useState("");
  const emps = useQuery({ queryKey: ["employees"], queryFn: () => api<Employee[]>("/api/v1/employees") });
  const depts = useQuery({ queryKey: ["departments"], queryFn: () => api<Department[]>("/api/v1/departments") });
  const create = useMutation({
    mutationFn: () => api<Employee>("/api/v1/employees", { body: { full_name: fullName.trim(), title: title.trim(), department_id: dept || null } }),
    onSuccess: () => { setFullName(""); setTitle(""); void qc.invalidateQueries({ queryKey: ["employees"] }); },
  });
  const submit = (e: FormEvent) => { e.preventDefault(); create.mutate(); };
  const deptName = (id: string | null) => depts.data?.find((d) => d.id === id)?.name ?? "—";
  return (
    <section className="page">
      <header className="page-header">
        <div><p className="eyebrow">People</p><h1>Employees</h1></div>
      </header>
      <section className="panel">
        <form className="content-form" onSubmit={submit}>
          <input value={fullName} onChange={(e) => setFullName(e.target.value)} placeholder="Full name" required maxLength={200} aria-label="Full name" />
          <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Job title" maxLength={200} aria-label="Title" />
          <select value={dept} onChange={(e) => setDept(e.target.value)} aria-label="Department">
            <option value="">No department</option>
            {depts.data?.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
          </select>
          <button disabled={create.isPending}>{create.isPending ? "Adding…" : "Add employee"}</button>
        </form>
        {create.isError && <p role="alert" className="error">{create.error.message}</p>}
        {emps.isPending && <p>Loading…</p>}
        {emps.isError && <p role="alert" className="error">{emps.error.message}</p>}
        {emps.data && (emps.data.length === 0 ? <p className="empty-text">No employees yet.</p> : (
          <div className="table-wrap"><table><thead><tr><th>Name</th><th>Title</th><th>Department</th></tr></thead>
            <tbody>{emps.data.map((e) => <tr key={e.id}><td><strong>{e.full_name}</strong></td><td>{e.title || "—"}</td><td>{deptName(e.department_id)}</td></tr>)}</tbody></table></div>
        ))}
      </section>
    </section>
  );
}
