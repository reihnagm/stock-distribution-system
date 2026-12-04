'use client';
import { useEffect, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Endpoint={id:number;name:string;url:string;is_active:boolean};
type Delivery={id:number;endpoint_id:number;event_type:string;status:string;attempts:number;last_error:string;response_code:number;created_at:string};
export default function WebhooksPage(){
 const [eps,setEps]=useState<Endpoint[]>([]),[rows,setRows]=useState<Delivery[]>([]),[msg,setMsg]=useState('');
 const [name,setName]=useState(''),[url,setUrl]=useState(''),[secret,setSecret]=useState(''),[events,setEvents]=useState('stock.updated,transfer.received,sale.created');
 async function load(){try{setEps(await api('/webhook-endpoints'));setRows(await api('/webhook-deliveries'));}catch(e){setMsg((e as Error).message)}}
 useEffect(()=>{load()},[]);
 async function create(){try{if(!name.trim()||!url.trim()||!secret.trim()){setMsg('Name, URL, dan secret wajib diisi.');return}await api('/webhook-endpoints',{method:'POST',headers:{'Idempotency-Key':`wh-${Date.now()}`},body:JSON.stringify({name,url,secret,events:events.split(',').map(v=>v.trim()).filter(Boolean)})});setName('');setUrl('');setSecret('');setMsg('Endpoint dibuat');await load()}catch(e){setMsg((e as Error).message)}}
 async function test(id:number){await api(`/webhook-endpoints/${id}/test`,{method:'POST',headers:{'Idempotency-Key':`wh-test-${id}-${Date.now()}`}});setMsg('Test delivery masuk queue');setTimeout(load,800)}
 async function retry(id:number){await api(`/webhook-deliveries/${id}/retry`,{method:'POST',headers:{'Idempotency-Key':`wh-retry-${id}-${Date.now()}`}});setMsg('Delivery di-retry');setTimeout(load,800)}
 return <Shell><h1>Webhook Delivery</h1><p>Outbound webhook dengan delivery log, signature, retry dan status.</p>
 <div className="card"><input value={name} onChange={e=>setName(e.target.value)} placeholder="Name"/><input value={url} onChange={e=>setUrl(e.target.value)} placeholder="URL"/><input value={secret} onChange={e=>setSecret(e.target.value)} placeholder="Secret"/><input value={events} onChange={e=>setEvents(e.target.value)} placeholder="Events comma separated"/><button onClick={create}>Tambah Endpoint</button>{msg&&<p>{msg}</p>}</div>
 <div className="card"><h3>Endpoints</h3><table><thead><tr><th>Name</th><th>URL</th><th>Status</th><th>Action</th></tr></thead><tbody>{eps.map(e=><tr key={e.id}><td>{e.name}</td><td>{e.url}</td><td>{e.is_active?'ACTIVE':'OFF'}</td><td><button onClick={()=>test(e.id)}>Test</button></td></tr>)}</tbody></table></div>
 <div className="card"><h3>Deliveries</h3><table><thead><tr><th>ID</th><th>Event</th><th>Status</th><th>Attempts</th><th>HTTP</th><th>Error</th><th>Action</th></tr></thead><tbody>{rows.map(r=><tr key={r.id}><td>{r.id}</td><td>{r.event_type}</td><td>{r.status}</td><td>{r.attempts}</td><td>{r.response_code||'-'}</td><td>{r.last_error||'-'}</td><td><button onClick={()=>retry(r.id)}>Retry</button></td></tr>)}</tbody></table></div>
 </Shell>
}
