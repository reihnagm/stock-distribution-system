'use client';
import {useEffect,useState} from 'react';import{Shell}from'@/components/Shell';import{api}from'@/lib/api';import{connectRealtime}from'@/lib/realtime';
type Sale={id:number;external_id:string;source:string;store_id:number;invoice_no:string;total_amount:number;status:string;sold_at:string;items:{product_id:number;quantity:number;unit_price:number}[]};
export default function Page(){const[rows,setRows]=useState<Sale[]>([]);const[event,setEvent]=useState('');const load=()=>api('/sales').then(setRows);useEffect(()=>{load();const ws=connectRealtime(e=>{if(e.type==='sale.created'){setEvent('Penjualan POS masuk secara realtime');load()}});return()=>ws.close()},[]);return <Shell><div className="page-head"><div><h1>POS Sales</h1><p>Endpoint webhook Pawoon: <code>POST /api/v1/integrations/pawoon/webhook</code>. Transaksi idempotent dan stock dikurangi FEFO.</p></div></div>{event&&<p className="success">{event}</p>}<div className="card"><h3>Contoh payload Pawoon</h3><pre>{`{
  "id": "PAW-10001",
  "invoice_no": "INV-10001",
  "store_id": 1,
  "total_amount": 12000,
  "status": "PAID",
  "items": [{"sku":"AQUA-600","quantity":1,"unit_price":12000}]
}`}</pre><p>Header signature: HMAC-SHA256 body menggunakan <code>PAWOON_WEBHOOK_SECRET</code> ke <code>X-Webhook-Signature</code>.</p></div><table className="table"><thead><tr><th>External ID</th><th>Store</th><th>Invoice</th><th>Total</th><th>Status</th><th>Qty</th></tr></thead><tbody>{rows.map(r=><tr key={r.id}><td>{r.external_id}</td><td>#{r.store_id}</td><td>{r.invoice_no}</td><td>Rp {r.total_amount.toLocaleString('id-ID')}</td><td><span className="badge">{r.status}</span></td><td>{r.items.reduce((a,b)=>a+b.quantity,0)}</td></tr>)}</tbody></table></Shell>}
