'use client';

import { useEffect, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';
import { connectRealtime } from '@/lib/realtime';

type StoreStock = { store_id: number; code: string; name: string; quantity: number; low_stock: number };
type Summary = {
  warehouse_stock: number;
  store_stock: number;
  store_stocks: StoreStock[];
  pending_requests: number;
  in_transit: number;
  discrepancy: number;
  pending_adjustments: number;
  pending_damage: number;
  pending_emergency: number;
  sales_today: number;
  low_stock: number;
  expiring_30_days: number;
};

export default function Dashboard() {
  const [d, setD] = useState<Summary | null>(null);

  useEffect(() => {
    const load = () => api('/dashboard/summary').then(setD).catch(() => location.href = '/login');
    load();
    const ws = connectRealtime(() => load());
    return () => ws.close();
  }, []);

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Dashboard</h1>
          <p>Monitoring stock gudang, 4 store, approval, discrepancy, dan expiry.</p>
        </div>
        <span className="live-dot">● Real-time ready</span>
      </div>

      <div className="grid">
        <Metric t="Stock Gudang" v={d?.warehouse_stock} />
        <Metric t="Total Stock Store" v={d?.store_stock} />
        <Metric t="Pending Request" v={d?.pending_requests} />
        <Metric t="In Transit" v={d?.in_transit} />
        <Metric t="Discrepancy" v={d?.discrepancy} danger={(d?.discrepancy ?? 0) > 0} />
        <Metric t="Pending Adjustment" v={d?.pending_adjustments} />
        <Metric t="Pending Damage" v={d?.pending_damage} />
        <Metric t="Emergency Verify" v={d?.pending_emergency} />
        <Metric t="Sales Hari Ini" v={d?.sales_today} money />
        <Metric t="Low Stock" v={d?.low_stock} warning={(d?.low_stock ?? 0) > 0} />
        <Metric t="Expired <=30 Hari" v={d?.expiring_30_days} warning={(d?.expiring_30_days ?? 0) > 0} />
      </div>

      <section className="card section-card">
        <div className="section-head">
          <div>
            <h3>Stock Per Store</h3>
            <p className="muted">Breakdown 4 store untuk monitoring cepat.</p>
          </div>
          <span className="badge">{d?.store_stocks?.length ?? 0} store</span>
        </div>
        <div className="store-grid">
          {(d?.store_stocks ?? []).map((store) => (
            <div className="store-panel" key={store.store_id}>
              <div>
                <span className="badge">{store.code}</span>
                <h4>{store.name}</h4>
              </div>
              <div className="metric small">{store.quantity ?? 0}</div>
              <span className={store.low_stock > 0 ? 'badge warning' : 'badge success'}>
                {store.low_stock > 0 ? `${store.low_stock} low stock` : 'Stock aman'}
              </span>
            </div>
          ))}
        </div>
      </section>
    </Shell>
  );
}

function Metric({ t, v, money = false, warning = false, danger = false }: { t: string; v: number | undefined; money?: boolean; warning?: boolean; danger?: boolean }) {
  const badgeClass = danger ? 'metric danger' : warning ? 'metric warning' : 'metric';
  return (
    <div className="card">
      <span>{t}</span>
      <div className={badgeClass}>{v === undefined ? '-' : money ? `Rp ${v.toLocaleString('id-ID')}` : v}</div>
    </div>
  );
}
