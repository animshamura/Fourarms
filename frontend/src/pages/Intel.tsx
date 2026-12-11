import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../api";

export default function Intel(){
 const qc=useQueryClient(); const summary=useQuery({queryKey:["intel-summary"],queryFn:()=>api<Record<string,number>>("/api/v1/intel/summary")});
 const nodes=useQuery({queryKey:["intel-nodes"],queryFn:()=>api<any[]>("/api/v1/intel/nodes")});
 const add=useMutation({mutationFn:(label:string)=>api("/api/v1/intel/nodes",{body:{label,kind:"entity",properties:{}}}),onSuccess:()=>qc.invalidateQueries({queryKey:["intel-nodes"]})});
 return <section className="page"><header className="page-header"><div><p className="eyebrow">INTEL</p><h1>Analytics & Knowledge</h1></div></header><div className="dashboard-grid dashboard-stats">{Object.entries(summary.data??{}).map(([k,v])=><article className="stat-card" key={k}><div className="stat-card-top"><p>{k.replaceAll("_"," ")}</p><span className="card-index">AI</span></div><strong>{v}</strong><span>Live workspace metric</span></article>)}</div><section className="panel"><div className="panel-heading"><div><p className="eyebrow">Knowledge graph</p><h2>Connected entities</h2></div><button onClick={()=>{const label=prompt("Entity label");if(label)add.mutate(label)}}>Add entity</button></div><div className="permission-list">{nodes.data?.map(n=><span key={n.id}>{n.label} · {n.kind}</span>)}</div>{nodes.data?.length===0&&<p className="empty-text">No knowledge entities yet.</p>}</section></section>
}