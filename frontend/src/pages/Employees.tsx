import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type Department, type Employee } from "../api";

export default function Employees() {
  const qc = useQueryClient();
  const [fullName, setFullName] = useState("");
  const [title, setTitle] = useState("");
  const [dept, setDept] = useState("");
  const [search, setSearch] = useState("");
  const [deptFilter, setDeptFilter] = useState("");
  const [editing, setEditing] = useState<Employee | null>(null);
  const emps = useQuery({ queryKey: ["employees"], queryFn: () => api<Employee[]>("/api/v1/employees") });
  const depts = useQuery({ queryKey: ["departments"], queryFn: () => api<Department[]>("/api/v1/departments") });
  const refresh = () => void qc.invalidateQueries({ queryKey: ["employees"] });
  const create = useMutation({ mutationFn: () => api<Employee>("/api/v1/employees", { body: { full_name: fullName.trim(), title: title.trim(), department_id: dept || null } }), onSuccess: () => { setFullName(""); setTitle(""); setDept(""); refresh(); } });
  const update = useMutation({ mutationFn: (employee: Employee) => api<Employee>(`/api/v1/employees/${employee.id}`, { method: "PATCH", body: { full_name: employee.full_name.trim(), title: employee.title.trim(), department_id: employee.department_id } }), onSuccess: () => { setEditing(null); refresh(); } });
  const remove = useMutation({ mutationFn: (id: string) => api<void>(`/api/v1/employees/${id}`, { method: "DELETE" }), onSuccess: refresh });
  const submit = (e: FormEvent) => { e.preventDefault(); create.mutate(); };
  const deptName = (id: string | null) => depts.data?.find((d) => d.id === id)?.name ?? "—";
  const visibleEmployees = (emps.data ?? []).filter((employee) => {
    const matchesSearch = `${employee.full_name} ${employee.title}`.toLowerCase().includes(search.trim().toLowerCase());
    const matchesDepartment = !deptFilter || (deptFilter === "unassigned" ? !employee.department_id : employee.department_id === deptFilter);
    return matchesSearch && matchesDepartment;
  });
  return (
    <section className="page">
      <header className="page-header"><div><p className="eyebrow">People</p><h1>Employees</h1></div></header>
      <section className="panel">
        <form className="content-form" onSubmit={submit}>
          <input value={fullName} onChange={(e) => setFullName(e.target.value)} placeholder="Full name" required maxLength={200} aria-label="Full name" />
          <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Job title" maxLength={200} aria-label="Title" />
          <select value={dept} onChange={(e) => setDept(e.target.value)} aria-label="Department"><option value="">No department</option>{depts.data?.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}</select>
          <button disabled={create.isPending}>{create.isPending ? "Adding…" : "Add employee"}</button>
        </form>
        {(create.isError || update.isError || remove.isError) && <p role="alert" className="error">{(create.error ?? update.error ?? remove.error)?.message}</p>}
        {emps.isPending && <p>Loading…</p>}
        {emps.isError && <p role="alert" className="error">{emps.error.message}</p>}
        {emps.data && (emps.data.length === 0 ? <p className="empty-text">No employees yet.</p> : (
          <>
            <div className="filter-bar">
              <input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search people or titles" aria-label="Search employees" />
              <select value={deptFilter} onChange={(event) => setDeptFilter(event.target.value)} aria-label="Filter employees by department"><option value="">All departments</option><option value="unassigned">Unassigned</option>{depts.data?.map((department) => <option key={department.id} value={department.id}>{department.name}</option>)}</select>
              <span className="filter-count">{visibleEmployees.length} of {emps.data.length} people</span>
            </div>
            {visibleEmployees.length === 0 ? <p className="empty-text">No employees match these filters.</p> : (
              <div className="table-wrap"><table><thead><tr><th>Name</th><th>Title</th><th>Department</th><th>Actions</th></tr></thead><tbody>{visibleEmployees.map((employee) => (
                <tr key={employee.id}>{editing?.id === employee.id ? (
                  <><td><input aria-label="Edit employee name" value={editing.full_name} onChange={(e) => setEditing({...editing, full_name: e.target.value})} /></td><td><input aria-label="Edit employee title" value={editing.title} onChange={(e) => setEditing({...editing, title: e.target.value})} /></td><td><select aria-label="Edit employee department" value={editing.department_id ?? ""} onChange={(e) => setEditing({...editing, department_id: e.target.value || null})}><option value="">No department</option>{depts.data?.map((d)=><option key={d.id} value={d.id}>{d.name}</option>)}</select></td><td><button onClick={() => update.mutate(editing)}>Save</button> <button className="secondary" onClick={() => setEditing(null)}>Cancel</button></td></>
                ) : (
                  <><td><strong>{employee.full_name}</strong></td><td>{employee.title || "—"}</td><td>{deptName(employee.department_id)}</td><td><button onClick={() => setEditing(employee)}>Edit</button> <button className="danger" onClick={() => confirm("Delete this employee?") && remove.mutate(employee.id)}>Delete</button></td></>
                )}</tr>
              ))}</tbody></table></div>
            )}
          </>
        ))}
      </section>
    </section>
  );
}
