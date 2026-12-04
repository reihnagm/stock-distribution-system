#!/usr/bin/env sh
set -eu
API="${API:-http://localhost:8080/api/v1}"
EMAIL="${EMAIL:-admin@example.com}"
PASSWORD="${PASSWORD:-admin123}"

json_field() { python3 -c "import json,sys; print(json.load(sys.stdin)$1)"; }
TOKEN=$(curl -fsS -X POST "$API/auth/login" -H 'Content-Type: application/json' -d "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}" | json_field "['data']['access_token']")
AUTH="Authorization: Bearer $TOKEN"

echo "[1/6] receiving supplier -> warehouse"
REC=$(curl -fsS -X POST "$API/supplier-receivings" -H "$AUTH" -H 'Content-Type: application/json' -H "Idempotency-Key: e2e-rec-$(date +%s)" -d '{"supplier_id":1,"warehouse_id":1,"po_number":"E2E-PO","do_number":"E2E-DO","items":[{"product_id":1,"quantity":120,"batch_no":"E2E-BATCH"}]}')
echo "$REC" >/tmp/e2e-receiving.json

echo "[2/6] create stock request"
REQ=$(curl -fsS -X POST "$API/stock-requests" -H "$AUTH" -H 'Content-Type: application/json' -H "Idempotency-Key: e2e-req-$(date +%s)" -d '{"store_id":1,"reason":"E2E flow","items":[{"product_id":1,"quantity":24}]}')
REQ_ID=$(printf '%s' "$REQ" | json_field "['data']['id']")

echo "[3/6] approve request $REQ_ID"
curl -fsS -X POST "$API/stock-requests/$REQ_ID/approve" -H "$AUTH" -H "Idempotency-Key: e2e-approve-$REQ_ID" >/dev/null

echo "[4/6] create transfer"
TR=$(curl -fsS -X POST "$API/transfers" -H "$AUTH" -H 'Content-Type: application/json' -H "Idempotency-Key: e2e-transfer-$REQ_ID" -d "{\"stock_request_id\":$REQ_ID,\"warehouse_id\":1}")
TR_ID=$(printf '%s' "$TR" | json_field "['data']['id']")

echo "[5/6] receive transfer $TR_ID"
curl -fsS -X POST "$API/transfers/$TR_ID/receive" -H "$AUTH" -H 'Content-Type: application/json' -H "Idempotency-Key: e2e-receive-$TR_ID" -d '{"receive_full":true}' >/dev/null

echo "[6/6] verify store inventory"
curl -fsS "$API/inventory?location_type=STORE&location_id=1" -H "$AUTH"
echo "\nE2E core flow completed. POS Pawoon remains separately signature-tested by scripts/pawoon-webhook.sh."
