'use client';

import { useEffect, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Activity={id:number;type:string;points:number;notes:string;created_at:string};
type Productivity={user_id:number;user_name:string;store_id?:number;attendance_days:number;activities:number;points:number;hours_worked:number};

export default function ProductivityPage(){
  const [mine,setMine]=useState<Activity[]>([]); const [summary,setSummary]=useState<Productivity[]>([]); const [msg,setMsg]=useState('');
  const [form,setForm]=useState({type:'PICKING',points:'1',notes:''});
  async function load(){
    try { const m=await api('/activities/me?limit=50'); setMine(m.items??[]); } catch(e:any){setMsg(e.message)}
    try { const p=await api('/productivity'); setSummary(p.items??[]); } catch { /* role may not have activity.read */ }
  }
  useEffect(()=>{load()},[]);
  async function create(){ try{await api('/activities',{method:'POST',body:JSON.stringify({type:form.type,points:Number(form.points),notes:form.notes})});setMsg('Aktivitas dicatat.');setForm({...form,notes:''});await load()}catch(e:any){setMsg(e.message)} }
  return <Shell><div className="page-head"><div><h1>Shift Productivity</h1><p>Catat aktivitas saat shift aktif dan lihat output operasional.</p></div></div>
    {msg&&<div className="card" style={{marginBottom:16}}>{msg}</div>}
    <div className="two-col"><section className="card"><h3>Log Activity</h3><label>Type</label><select value={form.type} onChange={e=>setForm({...form,type:e.target.value})}><option>PICKING</option><option>RECEIVING</option><option>STOCK_OPNAME</option><option>TRANSFER</option><option>CUSTOMER_SERVICE</option><option>OTHER</option></select><label>Points</label><input type="number" min="1" max="100" value={form.points} onChange={e=>setForm({...form,points:e.target.value})}/><label>Notes</label><input value={form.notes} onChange={e=>setForm({...form,notes:e.target.value})}/><button className="btn" onClick={create}>Save Activity</button><small>Harus check-in Attendance terlebih dahulu.</small></section>
    <section className="card"><h3>My Recent Activity</h3>{mine.map(x=><div key={x.id} style={{padding:'10px 0',borderBottom:'1px solid #333'}}><b>{x.type}</b> · {x.points} pts<div>{x.notes}</div><small>{new Date(x.created_at).toLocaleString()}</small></div>)}</section></div>
    {summary.length>0&&<section className="card" style={{marginTop:16}}><h3>30 Day Productivity</h3><div className="table-wrap"><table className="table compact"><thead><tr><th>Employee</th><th>Days</th><th>Hours</th><th>Activities</th><th>Points</th></tr></thead><tbody>{summary.map(x=><tr key={x.user_id}><td>{x.user_name}</td><td>{x.attendance_days}</td><td>{x.hours_worked}</td><td>{x.activities}</td><td>{x.points}</td></tr>)}</tbody></table></div></section>}
  </Shell>
}
