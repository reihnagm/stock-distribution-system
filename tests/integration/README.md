# Integration & Race Tests

Start PostgreSQL and Redis first:

```bash
docker compose up -d postgres redis
```

Then run the live integration suite:

```bash
cd backend
RUN_INTEGRATION=1 go test ./integration -v
```

`TestConcurrentStockCannotGoNegative` starts with 10 units and fires 25 concurrent deductions. The invariant is exactly 10 successful transactions and final stock 0.

For API-level concurrency with k6:

```bash
k6 run -e TOKEN="<jwt>" -e SALE_ID=1 tests/load/stock-race.js
```
