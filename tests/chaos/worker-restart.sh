#!/usr/bin/env sh
set -eu
echo '[1] restart worker during queue processing'; docker compose restart worker
echo '[2] worker should reconnect to Redis/PostgreSQL and continue scheduled/outbox processing'; docker compose logs --tail=80 worker
