import http from 'k6/http';
import { check } from 'k6';
export const options = { vus: 100, iterations: 500 };
export default function () {
  const token = __ENV.TOKEN;
  const requestId = Number(__ENV.STOCK_REQUEST_ID || 1);
  const payload = JSON.stringify({ stock_request_id: requestId, warehouse_id: 1 });
  const params = { headers: { Authorization: `Bearer ${token}`, 'Content-Type':'application/json', 'Idempotency-Key': `k6-transfer-${requestId}-${__VU}-${__ITER}` } };
  const r = http.post('http://localhost:8080/api/v1/transfers', payload, params);
  check(r, { 'no server error': x => x.status < 500 });
}
