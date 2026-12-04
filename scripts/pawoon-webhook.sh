#!/usr/bin/env sh
set -eu

SECRET="${PAWOON_WEBHOOK_SECRET:-dev-pawoon-secret}"
URL="${PAWOON_WEBHOOK_URL:-http://localhost:8080/api/v1/integrations/pawoon/webhook}"
ID="PAW-$(date +%s)"
BODY=$(cat <<JSON
{"id":"$ID","invoice_no":"INV-$ID","store_id":1,"total_amount":12000,"status":"PAID","items":[{"sku":"AQUA-600","quantity":1,"unit_price":12000}]}
JSON
)
SIGNATURE=$(printf '%s' "$BODY" | openssl dgst -sha256 -hmac "$SECRET" -hex | awk '{print $2}')

curl -sS -X POST "$URL" \
  -H 'Content-Type: application/json' \
  -H "X-Webhook-Signature: $SIGNATURE" \
  -d "$BODY"
printf '\n'
