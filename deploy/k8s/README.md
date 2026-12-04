# Kubernetes v11

Ganti image GHCR, secret, domain, dan storage class sebelum production. Jalankan migration sebagai Job/CI step sebelum rolling deployment. Untuk production nyata, PostgreSQL dan Redis sebaiknya managed service atau cluster HA, bukan manifest bootstrap ini.

```bash
kubectl apply -f namespace.yaml
kubectl apply -f config.yaml
kubectl apply -f data.yaml
kubectl apply -f backend.yaml
kubectl apply -f frontend.yaml
kubectl apply -f ingress.yaml
```


V11 menambahkan deployment worker terpisah (`worker.yaml`) untuk outbox, Redis queue consumer, scheduler, reconciliation, snapshot, dan webhook delivery. Scale API dan worker secara independen.
