'use client';
import {useEffect,useState} from 'react';
import {Shell} from '@/components/Shell';

type Metrics={requests_total:number;errors_5xx_total:number;avg_latency_ms:number};
export default function Page(){
  const[m,setM]=useState<Metrics|null>(null);const[e,setE]=useState('');
  useEffect(()=>{const load=()=>fetch('http://localhost:8080/metrics/json').then(r=>r.json()).then(setM).catch(x=>setE(String(x)));load();const t=setInterval(load,10000);return()=>clearInterval(t)},[]);
  return <Shell><div className="page-head"><div><h1>Operations & Observability</h1><p>Metrics backend, tracing, queue worker, Prometheus dan Grafana.</p></div></div>
  {e&&<p className="error">{e}</p>}
  <div className="grid cards"><div className="card"><h3>HTTP Requests</h3><strong>{m?.requests_total??'-'}</strong></div><div className="card"><h3>5xx Errors</h3><strong>{m?.errors_5xx_total??'-'}</strong></div><div className="card"><h3>Avg Latency</h3><strong>{m?.avg_latency_ms??'-'} ms</strong></div></div>
  <div className="card"><h3>Monitoring URLs</h3><p>Prometheus: http://localhost:9090</p><p>Grafana: http://localhost:3001 (admin / admin)</p><p>Setiap response API juga memiliki X-Request-ID dan X-Trace-ID untuk correlation.</p></div>
  </Shell>
}
