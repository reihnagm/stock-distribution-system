'use client';
import { useEffect, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Job={id:string;type:string;attempts:number;max_attempts:number;data:Record<string,unknown>};
export default function DLQPage(){
 const [rows,setRows]=useState<Job[]>([]); const [message,setMessage]=useState('');
 async function load(){ try{const d=await api('/operations/dlq');setRows(d.items??[])}catch(e){setMessage((e as Error).message)} }
 useEffect(()=>{load()},[]);
 async function requeueAll(){ try{const d=await api('/operations/dlq/requeue-all',{method:'POST',headers:{'Idempotency-Key':`dlq-all-${Date.now()}`}});setMessage(`${d.requeued} job dikembalikan ke queue`);await load()}catch(e){setMessage((e as Error).message)} }
 async function requeueOne(id:string){ await api(`/operations/dlq/${id}/requeue`,{method:'POST',headers:{'Idempotency-Key':`dlq-${id}-${Date.now()}`}}); setMessage(`Job ${id} di-requeue`); await load(); }
 async function remove(id:string){ if(!confirm('Hapus job ini dari DLQ?'))return; await api(`/operations/dlq/${id}`,{method:'DELETE',headers:{'Idempotency-Key':`dlq-del-${id}-${Date.now()}`}}); setMessage(`Job ${id} dihapus`); await load(); }
 return <Shell><h1>Dead Letter Queue</h1><p>Retry atau hapus job gagal satu per satu tanpa harus mengosongkan seluruh DLQ.</p>
 <div className="card"><button onClick={requeueAll}>Requeue Semua</button>{message&&<p>{message}</p>}</div>
 <div className="card"><table><thead><tr><th>ID</th><th>Type</th><th>Attempts</th><th>Last Error</th><th>Action</th></tr></thead><tbody>{rows.map(r=><tr key={r.id}><td><code>{r.id?.slice(0,8)}</code></td><td>{r.type}</td><td>{r.attempts}/{r.max_attempts}</td><td>{String(r.data?.last_error??'-')}</td><td><button onClick={()=>requeueOne(r.id)}>Retry</button> <button onClick={()=>remove(r.id)}>Delete</button></td></tr>)}</tbody></table>{rows.length===0&&<p>DLQ kosong.</p>}</div></Shell>
}
