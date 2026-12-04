'use client';

import { useEffect, useState } from 'react';
import { api } from '@/lib/api';
import { Shell } from '@/components/Shell';

type Discrepancy = { id: number; stock_transfer_id: number; status: string; resolution: string; notes: string; created_at: string };
type TransferItem = { id: number; product_id: number; batch_id: number; quantity: number; received_qty: number };
type Transfer = { id: number; transfer_no: string; status: string; store_id: number; warehouse_id: number; items: TransferItem[] };
type Product = { id: number; sku: string; name: string };
type Batch = { id: number; batch_no: string; expired_at?: string | null };

export default function Page() {
  const [rows, setRows] = useState<Discrepancy[]>([]);
  const [transfers, setTransfers] = useState<Record<number, Transfer>>({});
  const [products, setProducts] = useState<Product[]>([]);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [drafts, setDrafts] = useState<Record<number, { resolution: string; notes: string }>>({});
  const [msg, setMsg] = useState('');

  async function load() {
    const [discrepancyRows, productRows, batchRows] = await Promise.all([api('/discrepancies'), api('/products'), api('/batches')]) as [Discrepancy[], Product[], Batch[]];
    setRows(discrepancyRows);
    setProducts(productRows);
    setBatches(batchRows);
    setDrafts((current) => discrepancyRows.reduce<Record<number, { resolution: string; notes: string }>>((acc, row) => ({
      ...acc,
      [row.id]: current[row.id] || { resolution: 'ACCEPT_RECEIVED', notes: 'Qty fisik diterima sebagai final' },
    }), {}));

    const details = await Promise.all(discrepancyRows.map((row) => api(`/transfers/${row.stock_transfer_id}`).catch(() => null)));
    setTransfers(details.reduce<Record<number, Transfer>>((acc, detail) => {
      if (detail?.transfer) acc[detail.transfer.id] = detail.transfer;
      return acc;
    }, {}));
  }

  useEffect(() => {
    load().catch((e) => setMsg(e.message));
  }, []);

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

  async function resolve(id: number) {
    const draft = drafts[id] || { resolution: 'ACCEPT_RECEIVED', notes: '' };
    try {
      await api(`/discrepancies/${id}/resolve`, { method: 'POST', body: JSON.stringify(draft) });
      setMsg('Discrepancy berhasil ditutup');
      await load();
    } catch (e) {
      setMsg(e instanceof Error ? e.message : 'Gagal resolve discrepancy');
    }
  }

  function updateDraft(id: number, next: Partial<{ resolution: string; notes: string }>) {
    setDrafts((current) => ({ ...current, [id]: { ...(current[id] || { resolution: 'ACCEPT_RECEIVED', notes: '' }), ...next } }));
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Transfer Discrepancy</h1>
          <p>Tindak lanjut selisih receiving sebelum kasus ditutup.</p>
        </div>
      </div>
      {msg && <p className="success">{msg}</p>}

      <table className="table">
        <thead><tr><th>ID</th><th>Transfer</th><th>Selisih Item</th><th>Status</th><th>Resolusi</th><th>Action</th></tr></thead>
        <tbody>{rows.map((row) => {
          const transfer = transfers[row.stock_transfer_id];
          const draft = drafts[row.id] || { resolution: 'ACCEPT_RECEIVED', notes: '' };
          return (
            <tr key={row.id}>
              <td>{row.id}</td>
              <td>{transfer ? <div><b>{transfer.transfer_no}</b><br /><span className="muted">Gudang #{transfer.warehouse_id} → Store #{transfer.store_id}</span></div> : `#${row.stock_transfer_id}`}</td>
              <td>
                {transfer?.items.filter((item) => item.quantity !== item.received_qty).map((item) => (
                  <div key={item.id} className="line-item">
                    {productName(item.product_id)} · {batchName(item.batch_id)}
                    <br />
                    <span className="muted">Kirim {item.quantity}, terima {item.received_qty}, selisih {item.quantity - item.received_qty}</span>
                  </div>
                )) || '-'}
              </td>
              <td><span className={row.status === 'RESOLVED' ? 'badge success' : 'badge warning'}>{row.status}</span></td>
              <td>
                {row.status === 'RESOLVED' ? (
                  <div><b>{row.resolution || '-'}</b><br /><span className="muted">{row.notes || '-'}</span></div>
                ) : (
                  <div className="field compact-field">
                    <select value={draft.resolution} onChange={(e) => updateDraft(row.id, { resolution: e.target.value })}>
                      <option value="ACCEPT_RECEIVED">Accept Received</option>
                      <option value="INVESTIGATED">Investigated</option>
                      <option value="CLOSED">Closed</option>
                    </select>
                    <textarea value={draft.notes} onChange={(e) => updateDraft(row.id, { notes: e.target.value })} placeholder="Catatan resolve" rows={2} />
                  </div>
                )}
              </td>
              <td>{row.status !== 'RESOLVED' && <button className="btn" onClick={() => resolve(row.id)}>Resolve</button>}</td>
            </tr>
          );
        })}</tbody>
      </table>
    </Shell>
  );
}
