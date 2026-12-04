'use client';
import {useEffect,useState} from 'react';
import {Shell} from '@/components/Shell';
import {api} from '@/lib/api';

type Run={id:number;run_type:string;status:string;checked_rows:number;discrepancy_rows:number;started_at:string;finished_at?:string};
type Issue={id:number;run_id:number;location_type:string;location_id:number;product_id:number;batch_id:number;current_stock:number;ledger_expected:number;difference:number};
type AuditRun={id:number;status:string;checked_rows:number;invalid_rows:number;started_at:string};
export default function ReconciliationPage(){
 const [runs,setRuns]=useState<Run[]>([]),[issues,setIssues]=useState<Issue[]>([]),[audits,setAudits]=useState<AuditRun[]>([]),[msg,setMsg]=useState('');
 async function load(){try{setRuns(await api('/operations/reconciliation/runs'));setIssues(await api('/operations/reconciliation/issues'));setAudits(await api('/operations/audit-integrity/runs'));}catch(e){setMsg((e as Error).message)}}
 useEffect(()=>{load()},[]);
 async function runRecon(){setMsg('Running reconciliation...');await api('/operations/reconciliation/run',{method:'POST',headers:{'Idempotency-Key':`recon-${Date.now()}`}});setMsg('Reconciliation selesai');load()}
 async function snapshot(){await api('/operations/inventory-snapshots/run',{method:'POST',headers:{'Idempotency-Key':`snapshot-${Date.now()}`}});setMsg('Snapshot inventory dibuat')}
 async function audit(){await api('/operations/audit-integrity/run',{method:'POST',headers:{'Idempotency-Key':`audit-integrity-${Date.now()}`}});setMsg('Audit integrity check selesai');load()}
 return <Shell><h1>Inventory Reconciliation</h1><p>Bandingkan current stock dengan immutable inventory movement ledger, buat daily snapshot, dan cek integritas audit log.</p>
 <div className="card"><button onClick={runRecon}>Run Reconciliation</button> <button onClick={snapshot}>Snapshot Sekarang</button> <button onClick={audit}>Audit Integrity</button>{msg&&<p>{msg}</p>}</div>
 <div className="card"><h3>Reconciliation Runs</h3><table><thead><tr><th>ID</th><th>Status</th><th>Checked</th><th>Discrepancy</th><th>Started</th></tr></thead><tbody>{runs.map(r=><tr key={r.id}><td>{r.id}</td><td>{r.status}</td><td>{r.checked_rows}</td><td>{r.discrepancy_rows}</td><td>{new Date(r.started_at).toLocaleString()}</td></tr>)}</tbody></table></div>
 <div className="card"><h3>Latest Issues</h3><table><thead><tr><th>Run</th><th>Location</th><th>Product</th><th>Batch</th><th>Current</th><th>Ledger</th><th>Diff</th></tr></thead><tbody>{issues.map(i=><tr key={i.id}><td>{i.run_id}</td><td>{i.location_type} #{i.location_id}</td><td>{i.product_id}</td><td>{i.batch_id}</td><td>{i.current_stock}</td><td>{i.ledger_expected}</td><td>{i.difference}</td></tr>)}</tbody></table></div>
 <div className="card"><h3>Audit Integrity Runs</h3><table><thead><tr><th>ID</th><th>Status</th><th>Checked</th><th>Invalid</th></tr></thead><tbody>{audits.map(a=><tr key={a.id}><td>{a.id}</td><td>{a.status}</td><td>{a.checked_rows}</td><td>{a.invalid_rows}</td></tr>)}</tbody></table></div>
 </Shell>
}
