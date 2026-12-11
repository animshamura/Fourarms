import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type Team } from "../api";

export default function Teams() {
  const qc=useQueryClient(); const [name,setName]=useState("");
  const teams=useQuery({queryKey:["teams"],queryFn:()=>api<Team[]>("/api/v1/teams")});
  const create=useMutation({mutationFn:(name:string)=>api<Team>("/api/v1/teams",{body:{name}}),onSuccess:()=>{setName("");void qc.invalidateQueries({queryKey:["teams"]})}});
  const remove=useMutation({mutationFn:(id:string)=>api<void>(`/api/v1/teams/${id}`,{method:"DELETE"}),onSuccess:()=>qc.invalidateQueries({queryKey:["teams"]})});
  const submit=(e:FormEvent)=>{e.preventDefault();create.mutate(name.trim())};
  return <section className="page"><header className="page-header"><div><p className="eyebrow">Organization</p><h1>Teams</h1></div></header><section className="panel"><form className="content-form" onSubmit={submit}><input value={name} onChange={e=>setName(e.target.value)} required maxLength={200} aria-label="Team name" placeholder="New team name"/><button disabled={create.isPending}>Add team</button></form>{create.isError&&<p role="alert" className="error">{create.error.message}</p>}<div className="permission-list">{teams.data?.map(t=><span key={t.id}>{t.name}<button className="chip-remove" aria-label={`Delete ${t.name}`} onClick={()=>remove.mutate(t.id)}>×</button></span>)}</div>{teams.data?.length===0&&<p className="empty-text">No teams yet.</p>}</section></section>
}