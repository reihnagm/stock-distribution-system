'use client';

import { useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Warehouse = { id: number; name: string; code: string };
type Product = { id: number; sku: string; name: string; base_unit: string };
type Batch = { id: number; product_id: number; batch_no: string; expired_at?: string | null };
type Req = { id: number; request_no: string; store_id: number; status: string; items: { product_id: number; batch_id?: number; quantity: number }[] };
type Row = { id: number; transfer_no: string; store_id: number; warehouse_id: number; status: string; items: { id: number; product_id: number; batch_id: number; quantity: number; received_qty: number }[] };

export default function Page() {
  const [rows, setRows] = useState<Row[]>([]);
  const [requests, setRequests] = useState<Req[]>([]);
  const [warehouses, setWarehouses] = useState<Warehouse[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);
  const [createForm, setCreateForm] = useState({ stock_request_id: 0, warehouse_id: 0 });
  const [receiveDrafts, setReceiveDrafts] = useState<Record<number, Record<number, number>>>({});

  async function load() {
    const [transferRows, requestRows, warehouseRows, productRows, batchRows] = await Promise.all([api('/transfers'), api('/stock-requests'), api('/warehouses'), api('/products'), api('/batches')]);
    setRows(transferRows);
    setRequests(requestRows);
    setWarehouses(warehouseRows);
    setProducts(productRows);
    setBatches(batchRows);
    const firstApproved = requestRows.find((item: Req) => item.status === 'APPROVED');
    setCreateForm((current) => ({ stock_request_id: current.stock_request_id || firstApproved?.id || 0, warehouse_id: current.warehouse_id || warehouseRows[0]?.id || 0 }));
    setReceiveDrafts((current) => {
      const next = { ...current };
      transferRows.forEach((transfer: Row) => {
        next[transfer.id] = { ...(next[transfer.id] || {}) };
        transfer.items.forEach((item) => {
          if (next[transfer.id][item.id] === undefined) next[transfer.id][item.id] = item.quantity;
        });
      });
      return next;
    });
  }

  useEffect(() => {
    load().catch(() => {
      location.href = '/login';
    });
  }, []);

  const approvedRequests = useMemo(() => requests.filter((request) => request.status === 'APPROVED'), [requests]);

  function productName(productID: number) {
    const product = products.find((item) => item.id === productID);
    return product ? `${product.name} (${product.sku})` : `Product #${productID}`;
  }

  function batchName(batchID: number) {
    const batch = batches.find((item) => item.id === batchID);
    if (!batch) return `Batch #${batchID}`;
    const expiredAt = batch.expired_at ? new Date(batch.expired_at).toLocaleDateString('id-ID') : '-';
    return `${batch.batch_no} · exp ${expiredAt}`;
  }

  async function create() {
    const request = requests.find((item) => item.id === Number(createForm.stock_request_id));
    if (!request) return setError('Stock Request APPROVED wajib dipilih');
    if (!createForm.warehouse_id) return setError('Gudang wajib dipilih');

    setSaving(true);
    setError('');
    try {
      await api('/transfers', {
        method: 'POST',
        body: JSON.stringify({
          stock_request_id: request.id,
          warehouse_id: Number(createForm.warehouse_id),
          store_id: request.store_id,
          items: request.items.map((item) => ({ product_id: item.product_id, batch_id: item.batch_id ?? 0, quantity: item.quantity })),
        }),
      });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal membuat transfer');
    } finally {
      setSaving(false);
    }
  }

  async function receive(row: Row) {
    setSaving(true);
    setError('');
    try {
      await api(`/transfers/${row.id}/receive`, {
        method: 'POST',
        body: JSON.stringify({ items: row.items.map((item) => ({ item_id: item.id, received_qty: Number(receiveDrafts[row.id]?.[item.id] ?? item.quantity) })) }),
      });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal receive');
    } finally {
      setSaving(false);
    }
  }

  function setReceiveQty(transferID: number, itemID: number, quantity: number) {
    setReceiveDrafts((current) => ({ ...current, [transferID]: { ...(current[transferID] || {}), [itemID]: quantity } }));
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Transfers</h1>
          <p>Transfer dibuat dari request approved. Batch Auto FEFO dialokasikan saat transfer dibuat.</p>
        </div>
      </div>
      {error && <p className="error">{error}</p>}
      <section className="card" style={{ marginBottom: 18 }}>
        <h3>Buat Transfer</h3>
        <div className="two-col">
          <div className="field">
            <label>Approved Stock Request</label>
            <select value={createForm.stock_request_id} onChange={(e) => setCreateForm({ ...createForm, stock_request_id: Number(e.target.value) })}>
              <option value={0}>Pilih request</option>
              {approvedRequests.map((request) => <option key={request.id} value={request.id}>{request.request_no} · Store #{request.store_id} · {request.items.length} item</option>)}
            </select>
          </div>
          <div className="field">
            <label>Gudang</label>
            <select value={createForm.warehouse_id} onChange={(e) => setCreateForm({ ...createForm, warehouse_id: Number(e.target.value) })}>
              <option value={0}>Pilih gudang</option>
              {warehouses.map((warehouse) => <option key={warehouse.id} value={warehouse.id}>{warehouse.name} ({warehouse.code})</option>)}
            </select>
          </div>
        </div>
        <button className="btn" onClick={create} disabled={saving}>{saving ? 'Memproses...' : 'Create Transfer'}</button>
      </section>
      {requests.find((item) => item.id === createForm.stock_request_id) && (
        <div className="card section-card">
          <h3>Request Items</h3>
          <div className="unit-list">
            {requests.find((item) => item.id === createForm.stock_request_id)?.items.map((item, index) => (
              <span className="badge" key={`${item.product_id}-${item.batch_id}-${index}`}>
                {productName(item.product_id)} · {item.batch_id ? batchName(item.batch_id) : 'Auto FEFO'} · {item.quantity}
              </span>
            ))}
          </div>
        </div>
      )}

      <table className="table">
        <thead><tr><th>No</th><th>Gudang</th><th>Store</th><th>Status</th><th>Items</th><th>Aksi</th></tr></thead>
        <tbody>{rows.map((row) => <tr key={row.id}><td>{row.transfer_no}</td><td>#{row.warehouse_id}</td><td>#{row.store_id}</td><td><span className="badge">{row.status}</span></td><td>{row.items.map((item) => <div key={item.id} style={{ marginBottom: 8 }}>{productName(item.product_id)} · {batchName(item.batch_id)} · Kirim <b>{item.quantity}</b>{row.status === 'IN_TRANSIT' && <input type="number" min="0" max={item.quantity} value={receiveDrafts[row.id]?.[item.id] ?? item.quantity} onChange={(e) => setReceiveQty(row.id, item.id, Number(e.target.value))} style={{ width: 90, marginLeft: 8 }} />}{row.status !== 'IN_TRANSIT' && <span className="muted"> · diterima {item.received_qty}</span>}</div>)}</td><td><div className="actions"><Link className="btn secondary" href={`/qr-transfer?transfer_no=${encodeURIComponent(row.transfer_no)}`}>QR</Link>{row.status === 'IN_TRANSIT' && <><button className="btn secondary" onClick={() => setReceiveDrafts((current) => ({ ...current, [row.id]: row.items.reduce<Record<number, number>>((acc, item) => ({ ...acc, [item.id]: item.quantity }), {}) }))}>Isi Full</button><button className="btn" onClick={() => receive(row)} disabled={saving}>Receive Input</button></>}</div></td></tr>)}</tbody>
      </table>
    </Shell>
  );
}
