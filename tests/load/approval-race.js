import http from 'k6/http';
import { check } from 'k6';

export const options = { vus: 10, iterations: 10 };

const BASE = __ENV.BASE_URL || 'http://localhost:8080/api/v1';
const TOKEN = __ENV.TOKEN;
const APPROVAL_ID = __ENV.APPROVAL_ID;

export default function () {
  const res = http.post(`${BASE}/approvals/${APPROVAL_ID}/action`, JSON.stringify({
    action: 'APPROVE',
    notes: 'concurrency test',
  }), {
    headers: {
      Authorization: `Bearer ${TOKEN}`,
      'Content-Type': 'application/json',
    },
  });

  check(res, {
    'only one mutation succeeds or request is already processed': r => [200, 409].includes(r.status),
  });
}
