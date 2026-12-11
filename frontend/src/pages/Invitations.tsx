import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type Invitation } from "../api";

export default function Invitations() {
  const qc=useQueryClient(); const [email,setEmail]=useState(""); const [role,setRole]=useState("Member");
  const invitations=useQuery({queryKey:["invitations"],queryFn:()=>api<Invitation[]>("/api/v1/invitations")});
  const create=useMutation({mutationFn:()=>api<{invitation:Invitation;token:string}>("/api/v1/invitations",{body:{email,role}}),onSuccess:()=>{setEmail("");void qc.invalidateQueries({queryKey:["invitations"]})}});
  const revoke=useMutation({mutationFn:(id:string)=>api<void>(`/api/v1/invitations/${id}/revoke`,{method:"POST"}),onSuccess:()=>qc.invalidateQueries({queryKey:["invitations"]})});
  const submit=(e:FormEvent)=>{e.preventDefault();create.mutate()};
  return <section className="page"><header className="page-header"><div><p className="eyebrow">Access</p><h1>Invitations</h1></div></header><section className="panel"><form className="content-form" onSubmit={submit}><input type="email" value={email} onChange={e=>setEmail(e.target.value)} required placeholder="Email address" aria-label="Invite email"/><select value={role} onChange={e=>setRole(e.target.value)} aria-label="Invitation role"><option>Member</option><option>Admin</option></select><button disabled={create.isPending}>Invite</button></form>{create.isError&&<p role="alert" className="error">{create.error.message}</p>}<div className="table-wrap"><table><thead><tr><th>Email</th><th>Role</th><th>Status</th><th>Action</th></tr></thead><tbody>{invitations.data?.map(i=><tr key={i.id}><td>{i.email}</td><td>{i.role_name}</td><td>{i.status}</td><td>{i.status=== "pending"&&<button onClick={()=>revoke.mutate(i.id)}>Revoke</button>}</td></tr>)}</tbody></table></div>{invitations.data?.length===0&&<p className="empty-text">No invitations yet.</p>}</section></section>
}