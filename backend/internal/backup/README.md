# PostgreSQL backup / restore

Development backup:

```bash
docker compose exec -T postgres pg_dump -U postgres -Fc stock_distribution > stock_distribution.dump
```

Restore into an empty database:

```bash
docker compose exec -T postgres dropdb -U postgres --if-exists stock_distribution_restore
docker compose exec -T postgres createdb -U postgres stock_distribution_restore
cat stock_distribution.dump | docker compose exec -T postgres pg_restore -U postgres -d stock_distribution_restore --clean --if-exists
```

Production: store encrypted dumps outside the application host and regularly run a restore drill. A backup that has never been restored is not a verified backup.
