import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type Notification } from "../api";

export default function Notifications() {
  const qc=useQueryClient(); const q=useQuery({queryKey:["notifications"],queryFn:()=>api<Notification[]>("/api/v1/notifications")});
  const read=useMutation({mutationFn:(id:string)=>api<void>(`/api/v1/notifications/${id}/read`,{method:"POST"}),onSuccess:()=>qc.invalidateQueries({queryKey:["notifications"]})});
  return <section className="page"><header className="page-header"><div><p className="eyebrow">Updates</p><h1>Notifications</h1></div></header><section className="panel">{q.isPending&&<p>Loading…</p>}{q.isError&&<p role="alert" className="error">{q.error.message}</p>}<div className="activity-list">{q.data?.map(n=><article key={n.id}><div className="activity-icon">{n.read_at ? "✓" : "!"}</div><div><strong>{n.title}</strong><p>{n.body}</p></div>{!n.read_at&&<button onClick={()=>read.mutate(n.id)}>Mark read</button>}</article>)}</div>{q.data?.length===0&&<p className="empty-text">No notifications.</p>}</section></section>
}