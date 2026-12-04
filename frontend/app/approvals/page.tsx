'use client';

import { useEffect, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Approval = { id:number; approval_no:string; entity_type:string; entity_id:number; title:string; amount:number; status:string; current_step:number; created_at:string };
type Policy = { id:number; name:string; entity_type:string; description:string; steps:{id:number;step_order:number;role:string;name:string}[] };

export default function ApprovalsPage(){
  const [inbox,setInbox]=useState<Approval[]>([]);
  const [mine,setMine]=useState<Approval[]>([]);
  const [policies,setPolicies]=useState<Policy[]>([]);
  const [message,setMessage]=useState('');
  const [form,setForm]=useState({entity_type:'STOCK_ADJUSTMENT',entity_id:'',title:'',amount:'0'});

  async function load(){
    try {
      const [i,m,p] = await Promise.all([api('/approvals/inbox?limit=50'),api('/approvals/mine?limit=50'),api('/approval-policies')]);
      setInbox(i.items ?? []); setMine(m.items ?? []); setPolicies(p ?? []);
    } catch(e:any){ setMessage(e.message); }
  }
  useEffect(()=>{load()},[]);

  async function create(){
    try {
      if(!form.entity_type||!form.entity_id||!form.title.trim()){setMessage('Entity type, entity ID, dan title wajib diisi.');return}
      await api('/approvals',{method:'POST',body:JSON.stringify({entity_type:form.entity_type,entity_id:Number(form.entity_id),title:form.title,amount:Number(form.amount)})});
      setForm({...form,entity_id:'',title:'',amount:'0'});setMessage('Approval request dibuat.'); await load();
    } catch(e:any){ setMessage(e.message); }
  }
  async function act(id:number,action:'APPROVE'|'REJECT'){
    try { await api(`/approvals/${id}/action`,{method:'POST',body:JSON.stringify({action,notes:`${action} dari UI v6`})}); setMessage(`${action} berhasil`); await load(); }
    catch(e:any){ setMessage(e.message); }
  }

  return <Shell><div className="page-head"><div><h1>Approval Engine</h1><p>Workflow approval multi-level reusable berdasarkan policy.</p></div></div>
    {message && <div className="card" style={{marginBottom:16}}>{message}</div>}
    <div className="two-col">
      <section className="card"><h3>Create Approval</h3>
        <label>Entity type</label><select value={form.entity_type} onChange={e=>setForm({...form,entity_type:e.target.value})}>{policies.map(p=><option key={p.id} value={p.entity_type}>{p.entity_type}</option>)}</select>
        <label>Entity ID</label><input value={form.entity_id} onChange={e=>setForm({...form,entity_id:e.target.value})} placeholder="ID entity yang diajukan"/>
        <label>Title</label><input value={form.title} onChange={e=>setForm({...form,title:e.target.value})} placeholder="Judul approval"/>
        <label>Amount</label><input type="number" value={form.amount} onChange={e=>setForm({...form,amount:e.target.value})}/>
        <button className="btn" onClick={create}>Submit Approval</button>
      </section>
      <section className="card"><h3>Active Policies</h3>{policies.map(p=><div key={p.id} style={{padding:'10px 0',borderBottom:'1px solid #333'}}><b>{p.name}</b><div>{p.entity_type}</div><small>{p.steps.map(s=>`${s.step_order}. ${s.role}`).join(' → ')}</small></div>)}</section>
    </div>
    <section className="card" style={{marginTop:16}}><h3>Approval Inbox</h3><div className="table-wrap"><table className="table compact"><thead><tr><th>No</th><th>Title</th><th>Entity</th><th>Step</th><th>Status</th><th>Action</th></tr></thead><tbody>{inbox.map(x=><tr key={x.id}><td>{x.approval_no}</td><td>{x.title}</td><td>{x.entity_type} #{x.entity_id}</td><td>{x.current_step}</td><td>{x.status}</td><td><button className="btn" onClick={()=>act(x.id,'APPROVE')}>Approve</button> <button className="btn secondary" onClick={()=>act(x.id,'REJECT')}>Reject</button></td></tr>)}</tbody></table></div></section>
    <section className="card" style={{marginTop:16}}><h3>My Requests</h3><div className="table-wrap"><table className="table compact"><thead><tr><th>No</th><th>Title</th><th>Status</th><th>Current Step</th></tr></thead><tbody>{mine.map(x=><tr key={x.id}><td>{x.approval_no}</td><td>{x.title}</td><td>{x.status}</td><td>{x.current_step}</td></tr>)}</tbody></table></div></section>
  </Shell>
}
