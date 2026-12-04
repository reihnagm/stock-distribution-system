'use client';
import Link from 'next/link';
import { useEffect, useState } from 'react';
import { logout, api } from '@/lib/api';
import { connectRealtime } from '@/lib/realtime';

const groups = [
  ['Dashboard', [['Dashboard','/dashboard']]],
  ['Master Data', [['Products','/products'],['Units','/units'],['Stores','/stores'],['Suppliers','/suppliers'],['Warehouses','/warehouses'],['Batches & Expiry','/batches']]],
  ['Inventory', [['Stock','/inventory'],['Supplier Receiving','/receivings'],['Stock Request','/stock-requests'],['Transfer','/transfers'],['QR Transfer','/qr-transfer']]],
  ['Stock Control', [['Adjustment','/adjustments'],['Stock Opname','/opname'],['Damage','/damage'],['Emergency Stock','/emergency']]],
  ['Sales & Integration', [['POS Sales','/sales']]],
  ['Employee', [['Attendance & Shift','/attendance'],['Shift Productivity','/productivity']]],
  ['Administration', [['Users','/users'],['Roles & Permissions','/roles']]],
  ['Approval & Alerts', [['Approval Engine','/approvals'],['Discrepancy','/discrepancies'],['Notifications','/notifications']]],
  ['Monitoring', [['Operations','/operations'],['Reconciliation','/reconciliation'],['Dead Letter Queue','/dlq'],['Webhook Delivery','/webhooks'],['Reports','/reports'],['Audit Log','/audit-log']]],
] as const;

export function Shell({children}:{children:React.ReactNode}){
  const [unread,setUnread]=useState(0);
  async function loadUnread(){ try { const data=await api('/notifications/unread-count'); setUnread(Number(data.count)||0); } catch {} }
  useEffect(()=>{
    loadUnread();
    const timer=setInterval(loadUnread,30000);
    let socket:WebSocket|undefined;
    try { socket=connectRealtime(()=>loadUnread()); } catch {}
    return ()=>{clearInterval(timer); socket?.close()};
  },[]);
  return <div className="shell">
    <aside className="sidebar">
      <h2>StockControl</h2>
      <div className="sidebar-sub">Gudang Pusat → 4 Store</div>
      {groups.map(([title,items])=><div key={title} className="nav-group"><div className="nav-title">{title}</div>{items.map(([label,href])=><Link key={href} href={href}>{label}{href==='/notifications'&&unread>0?<span style={{marginLeft:8,padding:'2px 7px',borderRadius:999,background:'#fff',color:'#111',fontSize:11,fontWeight:700}}>{unread>99?'99+':unread}</span>:null}</Link>)}</div>)}
      <a onClick={()=>logout()} style={{cursor:'pointer'}}>Logout</a>
    </aside>
    <main className="main">{children}</main>
  </div>
}
