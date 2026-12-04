'use client';

import { useEffect, useMemo, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Store = { id: number; name: string; code: string };
type Product = { id: number; sku: string; name: string; base_unit: string };
type Batch = { id: number; product_id: number; batch_no: string; expired_at?: string | null };
type Stock = { id: number; location_type: string; location_id: number; product_id: number; batch_id: number; quantity: number };
type RequestItem = { product_id: number; batch_id: number; quantity: number };
type Row = {
  id: number;
  request_no: string;
  store_id: number;
  status: string;
  reason: string;
  items: RequestItem[];
};

const emptyItem = (productID = 0): RequestItem => ({
  product_id: productID,
  batch_id: 0,
  quantity: 1,
});

export default function Page() {
  const [rows, setRows] = useState<Row[]>([]);
  const [stores, setStores] = useState<Store[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [warehouseStocks, setWarehouseStocks] = useState<Stock[]>([]);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);
  const [form, setForm] = useState({
    store_id: 0,
    reason: '',
    items: [emptyItem()],
  });

  async function load() {
    const [requestRows, storeRows, productRows, batchRows, stockRows] = await Promise.all([
      api('/stock-requests'),
      api('/stores'),
      api('/products'),
      api('/batches'),
      api('/inventory?location_type=WAREHOUSE'),
    ]);

    setRows(requestRows);
    setStores(storeRows);
    setProducts(productRows);
    setBatches(batchRows);
    setWarehouseStocks(stockRows);

    setForm((current) => ({
      ...current,
      store_id: current.store_id || storeRows[0]?.id || 0,
      items: current.items.map((item) => ({
        ...item,
        product_id: item.product_id || productRows[0]?.id || 0,
      })),
    }));
  }

  useEffect(() => {
    load().catch(() => {
      location.href = '/login';
    });
  }, []);

  const batchesByProduct = useMemo(() => {
    return batches.reduce<Record<number, Batch[]>>((acc, batch) => {
      acc[batch.product_id] = [...(acc[batch.product_id] || []), batch];
      return acc;
    }, {});
  }, [batches]);

  const warehouseStockByBatch = useMemo(() => {
    return warehouseStocks.reduce<Record<number, number>>((acc, stock) => {
      acc[stock.batch_id] = (acc[stock.batch_id] || 0) + stock.quantity;
      return acc;
    }, {});
  }, [warehouseStocks]);

  const fefoBatchesByProduct = useMemo(() => {
    return batches.reduce<Record<number, Batch[]>>((acc, batch) => {
      const available = warehouseStockByBatch[batch.id] || 0;
      if (available <= 0) return acc;
      acc[batch.product_id] = [...(acc[batch.product_id] || []), batch];
      acc[batch.product_id].sort((a, b) => {
        const aTime = a.expired_at ? new Date(a.expired_at).getTime() : Number.MAX_SAFE_INTEGER;
        const bTime = b.expired_at ? new Date(b.expired_at).getTime() : Number.MAX_SAFE_INTEGER;
        return aTime - bTime || a.id - b.id;
      });
      return acc;
    }, {});
  }, [batches, warehouseStockByBatch]);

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

  function updateItem(index: number, next: Partial<RequestItem>) {
    setForm((current) => ({
      ...current,
      items: current.items.map((item, itemIndex) => {
        if (itemIndex !== index) return item;

        const merged = { ...item, ...next };
        if (next.product_id !== undefined) {
          merged.batch_id = 0;
        }

        return merged;
      }),
    }));
  }

  function addItem() {
    setForm((current) => ({
      ...current,
      items: [...current.items, emptyItem(products[0]?.id || 0)],
    }));
  }

  function removeItem(index: number) {
    setForm((current) => ({
      ...current,
      items: current.items.length === 1 ? current.items : current.items.filter((_, itemIndex) => itemIndex !== index),
    }));
  }

  async function create() {
    setError('');

    const items = form.items.map((item) => ({
      product_id: Number(item.product_id),
      batch_id: Number(item.batch_id),
      quantity: Number(item.quantity),
    }));

    if (!form.store_id) {
      setError('Store wajib dipilih');
      return;
    }

    if (items.some((item) => !item.product_id || item.quantity < 1)) {
      setError('Produk dan quantity wajib diisi untuk semua item');
      return;
    }

    setSaving(true);
    try {
      await api('/stock-requests', {
        method: 'POST',
        body: JSON.stringify({
          store_id: Number(form.store_id),
          reason: form.reason,
          items,
        }),
      });

      setForm({
        store_id: form.store_id,
        reason: '',
        items: [emptyItem(products[0]?.id || 0)],
      });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal membuat stock request');
    } finally {
      setSaving(false);
    }
  }

  async function approve(id: number) {
    setError('');
    try {
      await api(`/stock-requests/${id}/approve`, { method: 'POST' });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal approve stock request');
    }
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Stock Request</h1>
          <p>Store meminta stock ke gudang berdasarkan produk, batch manual, atau Auto FEFO.</p>
        </div>
      </div>

      {error && <p className="error">{error}</p>}

      <section className="card" style={{ marginBottom: 18 }}>
        <h3>Buat Request</h3>
        <div className="two-col">
          <div className="field">
            <label>Store</label>
            <select value={form.store_id} onChange={(e) => setForm({ ...form, store_id: Number(e.target.value) })}>
              <option value={0}>Pilih store</option>
              {stores.map((store) => (
                <option key={store.id} value={store.id}>
                  {store.name} ({store.code})
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label>Reason</label>
            <input
              value={form.reason}
              onChange={(e) => setForm({ ...form, reason: e.target.value })}
              placeholder="Contoh: Restock toko minggu ini"
            />
          </div>
        </div>

        <table className="table compact">
          <thead>
            <tr>
              <th>Product</th>
              <th>Batch / FEFO</th>
              <th>Qty</th>
              <th>Rekomendasi</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {form.items.map((item, index) => {
              const productBatches = batchesByProduct[item.product_id] || [];
              const fefoBatches = fefoBatchesByProduct[item.product_id] || [];
              const recommended = fefoBatches[0];

              return (
                <tr key={index}>
                  <td>
                    <select value={item.product_id} onChange={(e) => updateItem(index, { product_id: Number(e.target.value) })}>
                      <option value={0}>Pilih produk</option>
                      {products.map((product) => (
                        <option key={product.id} value={product.id}>
                          {product.name} ({product.sku})
                        </option>
                      ))}
                    </select>
                  </td>
                  <td>
                    <select value={item.batch_id} onChange={(e) => updateItem(index, { batch_id: Number(e.target.value) })}>
                      <option value={0}>Auto FEFO</option>
                      {productBatches.map((batch) => (
                        <option key={batch.id} value={batch.id}>
                          {batchName(batch.id)} · stok {warehouseStockByBatch[batch.id] || 0}
                        </option>
                      ))}
                    </select>
                  </td>
                  <td>
                    <input
                      type="number"
                      min="1"
                      value={item.quantity}
                      onChange={(e) => updateItem(index, { quantity: Number(e.target.value) })}
                      style={{ width: 110 }}
                    />
                  </td>
                  <td>
                    {recommended ? (
                      <span className="badge success">{recommended.batch_no} · {warehouseStockByBatch[recommended.id]} tersedia</span>
                    ) : (
                      <span className="badge warning">Tidak ada stok gudang</span>
                    )}
                  </td>
                  <td>
                    <button className="btn secondary" onClick={() => removeItem(index)}>
                      Hapus
                    </button>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>

        <div className="actions" style={{ marginTop: 12 }}>
          <button className="btn secondary" onClick={addItem}>
            Tambah Item
          </button>
          <button className="btn" onClick={create} disabled={saving}>
            {saving ? 'Menyimpan...' : 'Submit Request'}
          </button>
        </div>
      </section>

      <table className="table">
        <thead>
          <tr>
            <th>No</th>
            <th>Store</th>
            <th>Items</th>
            <th>Status</th>
            <th>Aksi</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id}>
              <td>{row.request_no}</td>
              <td>Store #{row.store_id}</td>
              <td>
                {row.items.map((item) => (
                  <div key={`${row.id}-${item.product_id}-${item.batch_id}`}>
                    {productName(item.product_id)} · {item.batch_id ? batchName(item.batch_id) : 'Auto FEFO'} · <b>{item.quantity}</b>
                  </div>
                ))}
              </td>
              <td>
                <span className="badge">{row.status}</span>
              </td>
              <td>
                {row.status === 'REQUESTED' && (
                  <button className="btn secondary" onClick={() => approve(row.id)}>
                    Approve
                  </button>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </Shell>
  );
}
