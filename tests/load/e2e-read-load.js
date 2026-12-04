import http from 'k6/http';
import { check, sleep } from 'k6';
export const options={stages:[{duration:'15s',target:50},{duration:'30s',target:100},{duration:'15s',target:0}],thresholds:{http_req_failed:['rate<0.01'],http_req_duration:['p(95)<500']}};
const API=__ENV.API||'http://localhost:8080/api/v1'; const TOKEN=__ENV.TOKEN;
export default function(){ const p={headers:{Authorization:`Bearer ${TOKEN}`}}; const a=http.get(`${API}/dashboard/summary`,p); const b=http.get(`${API}/inventory?location_type=STORE&location_id=1`,p); check(a,{'dashboard 200':r=>r.status===200});check(b,{'inventory 200':r=>r.status===200});sleep(0.2); }
