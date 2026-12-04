import http from 'k6/http';
import { check } from 'k6';

export const options = { scenarios: { race: { executor: 'shared-iterations', vus: 25, iterations: 25, maxDuration: '20s' } } };

const base = __ENV.BASE_URL || 'http://localhost:8080/api/v1';
const token = __ENV.TOKEN || '';
const saleId = __ENV.SALE_ID || '1';

export default function () {
  // Reversal is a convenient idempotent stock mutation endpoint. Only one request
  // should transition a PAID sale to REVERSED; the rest should fail safely.
  const r = http.post(`${base}/sales/${saleId}/reverse`, null, {headers:{Authorization:`Bearer ${token}`}});
  check(r, {'safe status': x => [200,400,404,409].includes(x.status)});
}
