#!/bin/sh
set -eu
mkdir -p /backups
stamp=$(date -u +%Y%m%dT%H%M%SZ)
file="/backups/stock_distribution_${stamp}.dump"
PGPASSWORD="${PGPASSWORD}" pg_dump -h "${PGHOST}" -U "${PGUSER}" -d "${PGDATABASE}" -Fc -f "$file"
find /backups -type f -name 'stock_distribution_*.dump' -mtime +"${BACKUP_RETENTION_DAYS:-7}" -delete
printf 'backup created: %s\n' "$file"
