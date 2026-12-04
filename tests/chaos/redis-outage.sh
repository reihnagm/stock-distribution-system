#!/usr/bin/env sh
set -eu
# Development chaos drill: prove committed DB state/outbox survives a temporary Redis outage.
echo '[1] stop Redis'; docker compose stop redis
echo '[2] perform a stock mutation manually/API while Redis is unavailable; transaction should commit and outbox remain PENDING/FAILED'
echo '[3] start Redis'; docker compose start redis
echo '[4] wait for worker/outbox dispatcher to replay pending events'; sleep 8
echo '[5] inspect outbox and webhook delivery tables / UI'
