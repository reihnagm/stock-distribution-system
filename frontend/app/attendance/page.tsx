'use client';
import {useEffect,useState} from 'react';
import {api} from '@/lib/api';
import {Shell} from '@/components/Shell';

type Shift={id:number;name:string;start_time:string;end_time:string};
type Attendance={id:number;store_id:number;shift_id:number;check_in_at:string;check_out_at?:string|null};
export default function AttendancePage(){
 const[shifts,setShifts]=useState<Shift[]>([]),[rows,setRows]=useState<Attendance[]>([]),[msg,setMsg]=useState('');
 async function load(){setShifts(await api('/shifts'));setRows(await api('/attendance/me'))}
 useEffect(()=>{load().catch(e=>setMsg(e.message))},[]);
 async function checkIn(shiftId:number){try{await api('/attendance/check-in',{method:'POST',body:JSON.stringify({store_id:1,shift_id:shiftId,latitude:0,longitude:0})});setMsg('Check-in berhasil');await load()}catch(e){setMsg(e instanceof Error?e.message:'Gagal')}}
 async function checkOut(){try{await api('/attendance/check-out',{method:'POST',body:'{}'});setMsg('Check-out berhasil');await load()}catch(e){setMsg(e instanceof Error?e.message:'Gagal')}}
 return <Shell><div className="page-head"><div><h1>Attendance & Shift</h1><p>Check-in/out terikat user, store, waktu, dan shift.</p></div><button className="btn secondary" onClick={checkOut}>Check Out</button></div>{msg&&<p className="success">{msg}</p>}<div className="grid">{shifts.map(s=><div className="card" key={s.id}><b>{s.name}</b><p>{s.start_time} - {s.end_time}</p><button className="btn" onClick={()=>checkIn(s.id)}>Check In Store 1</button></div>)}</div><h2>Riwayat Saya</h2><table className="table"><thead><tr><th>ID</th><th>Store</th><th>Shift</th><th>Check In</th><th>Check Out</th></tr></thead><tbody>{rows.map(r=><tr key={r.id}><td>{r.id}</td><td>{r.store_id}</td><td>{r.shift_id}</td><td>{new Date(r.check_in_at).toLocaleString()}</td><td>{r.check_out_at?new Date(r.check_out_at).toLocaleString():'ACTIVE'}</td></tr>)}</tbody></table></Shell>
}
