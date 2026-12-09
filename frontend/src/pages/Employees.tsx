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
  const emps = useQuery({ queryKey: ["employees"], queryFn: () => api<Employee[]>("/api/v1/employees") });
  const depts = useQuery({ queryKey: ["departments"], queryFn: () => api<Department[]>("/api/v1/departments") });
  const create = useMutation({
    mutationFn: () => api<Employee>("/api/v1/employees", { body: { full_name: fullName.trim(), title: title.trim(), department_id: dept || null } }),
    onSuccess: () => { setFullName(""); setTitle(""); void qc.invalidateQueries({ queryKey: ["employees"] }); },
  });
  const submit = (e: FormEvent) => { e.preventDefault(); create.mutate(); };
  const deptName = (id: string | null) => depts.data?.find((d) => d.id === id)?.name ?? "—";
  const visibleEmployees = (emps.data ?? []).filter((employee) => {
    const matchesSearch = `${employee.full_name} ${employee.title}`.toLowerCase().includes(search.trim().toLowerCase());
    const matchesDepartment = !deptFilter || (deptFilter === "unassigned" ? !employee.department_id : employee.department_id === deptFilter);
    return matchesSearch && matchesDepartment;
  });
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
          <>
            <div className="filter-bar">
              <input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search people or titles" aria-label="Search employees" />
              <select value={deptFilter} onChange={(event) => setDeptFilter(event.target.value)} aria-label="Filter employees by department">
                <option value="">All departments</option>
                <option value="unassigned">Unassigned</option>
                {depts.data?.map((department) => <option key={department.id} value={department.id}>{department.name}</option>)}
              </select>
              <span className="filter-count">{visibleEmployees.length} of {emps.data.length} people</span>
            </div>
            {visibleEmployees.length === 0 ? <p className="empty-text">No employees match these filters.</p> : (
              <div className="table-wrap"><table><thead><tr><th>Name</th><th>Title</th><th>Department</th></tr></thead>
                <tbody>{visibleEmployees.map((employee) => <tr key={employee.id}><td><strong>{employee.full_name}</strong></td><td>{employee.title || "—"}</td><td>{deptName(employee.department_id)}</td></tr>)}</tbody></table></div>
            )}
          </>
        ))}
      </section>
    </section>
  );
}
