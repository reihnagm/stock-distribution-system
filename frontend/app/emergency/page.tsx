'use client';

import { useEffect, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';
import { connectRealtime } from '@/lib/realtime';

type Store = { id: number; name: string; code: string };
type Warehouse = { id: number; name: string; code: string };
type Product = { id: number; sku: string; name: string };
type ItemForm = { product_id: number; quantity: number };
type Row = { id: number; emergency_no: string; warehouse_id: number; store_id: number; reason: string; status: string; items: { product_id: number; batch_id: number; quantity: number }[] };

const emptyItem = (productID = 0): ItemForm => ({ product_id: productID, quantity: 1 });

export default function Page() {
  const [rows, setRows] = useState<Row[]>([]);
  const [stores, setStores] = useState<Store[]>([]);
  const [warehouses, setWarehouses] = useState<Warehouse[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [error, setError] = useState('');
  const [event, setEvent] = useState('');
  const [saving, setSaving] = useState(false);
  const [form, setForm] = useState({ warehouse_id: 0, store_id: 0, reason: '', items: [emptyItem()] });

  async function load() {
    const [emergencyRows, storeRows, warehouseRows, productRows] = await Promise.all([api('/emergency-stocks'), api('/stores'), api('/warehouses'), api('/products')]);
    setRows(emergencyRows);
    setStores(storeRows);
    setWarehouses(warehouseRows);
    setProducts(productRows);
    setForm((current) => ({
      ...current,
      store_id: current.store_id || storeRows[0]?.id || 0,
      warehouse_id: current.warehouse_id || warehouseRows[0]?.id || 0,
      items: current.items.map((item) => ({ ...item, product_id: item.product_id || productRows[0]?.id || 0 })),
    }));
  }

  useEffect(() => {
    load().catch(() => {
      location.href = '/login';
    });
    const ws = connectRealtime((e) => {
      if (e.type.startsWith('emergency.')) {
        setEvent(e.type);
        load();
      }
    });
    return () => ws.close();
  }, []);

  function productName(productID: number) {
    const product = products.find((item) => item.id === productID);
    return product ? `${product.name} (${product.sku})` : `P${productID}`;
  }

  async function create() {
    setError('');
    const items = form.items.map((item) => ({ product_id: Number(item.product_id), quantity: Number(item.quantity) }));
    if (!form.warehouse_id || !form.store_id || !form.reason.trim()) return setError('Gudang, store, dan reason wajib diisi');
    if (items.some((item) => !item.product_id || item.quantity < 1)) return setError('Produk dan quantity wajib diisi untuk semua item');

    setSaving(true);
    try {
      await api('/emergency-stocks', { method: 'POST', body: JSON.stringify({ warehouse_id: Number(form.warehouse_id), store_id: Number(form.store_id), reason: form.reason, items }) });
      setForm({ warehouse_id: form.warehouse_id, store_id: form.store_id, reason: '', items: [emptyItem(products[0]?.id || 0)] });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal membuat emergency stock');
    } finally {
      setSaving(false);
    }
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Emergency Stock</h1>
          <p>Barang boleh bergerak dulu, tetapi request tetap diinput dari gudang, store, item, dan alasan asli.</p>
        </div>
      </div>
      {event && <p className="success">Realtime event: {event}</p>}
      {error && <p className="error">{error}</p>}
      <section className="card" style={{ marginBottom: 18 }}>
        <h3>Buat Emergency Stock</h3>
        <div className="two-col">
          <div className="field">
            <label>Gudang</label>
            <select value={form.warehouse_id} onChange={(e) => setForm({ ...form, warehouse_id: Number(e.target.value) })}>
              <option value={0}>Pilih gudang</option>
              {warehouses.map((warehouse) => <option key={warehouse.id} value={warehouse.id}>{warehouse.name} ({warehouse.code})</option>)}
            </select>
          </div>
          <div className="field">
            <label>Store</label>
            <select value={form.store_id} onChange={(e) => setForm({ ...form, store_id: Number(e.target.value) })}>
              <option value={0}>Pilih store</option>
              {stores.map((store) => <option key={store.id} value={store.id}>{store.name} ({store.code})</option>)}
            </select>
          </div>
        </div>
        <div className="field">
          <label>Reason</label>
          <textarea value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} placeholder="Contoh: Store kehabisan stock untuk penjualan urgent" />
        </div>
        <table className="table compact">
          <thead><tr><th>Product</th><th>Qty</th><th></th></tr></thead>
          <tbody>{form.items.map((item, index) => <tr key={index}><td><select value={item.product_id} onChange={(e) => setForm((current) => ({ ...current, items: current.items.map((row, itemIndex) => itemIndex === index ? { ...row, product_id: Number(e.target.value) } : row) }))}><option value={0}>Pilih produk</option>{products.map((product) => <option key={product.id} value={product.id}>{product.name} ({product.sku})</option>)}</select></td><td><input type="number" min="1" value={item.quantity} onChange={(e) => setForm((current) => ({ ...current, items: current.items.map((row, itemIndex) => itemIndex === index ? { ...row, quantity: Number(e.target.value) } : row) }))} style={{ width: 100 }} /></td><td><button className="btn secondary" onClick={() => setForm((current) => ({ ...current, items: current.items.length === 1 ? current.items : current.items.filter((_, itemIndex) => itemIndex !== index) }))}>Hapus</button></td></tr>)}</tbody>
        </table>
        <div className="actions" style={{ marginTop: 12 }}>
          <button className="btn secondary" onClick={() => setForm((current) => ({ ...current, items: [...current.items, emptyItem(products[0]?.id || 0)] }))}>Tambah Item</button>
          <button className="btn" onClick={create} disabled={saving}>{saving ? 'Menyimpan...' : 'Submit Emergency'}</button>
        </div>
      </section>
      <table className="table">
        <thead><tr><th>No</th><th>Gudang</th><th>Store</th><th>Reason</th><th>Status</th><th>Items</th><th>Aksi</th></tr></thead>
        <tbody>{rows.map((row) => <tr key={row.id}><td>{row.emergency_no}</td><td>#{row.warehouse_id}</td><td>#{row.store_id}</td><td>{row.reason}</td><td><span className="badge">{row.status}</span></td><td>{row.items.map((item) => <div key={`${row.id}-${item.product_id}-${item.batch_id}`}>{productName(item.product_id)} · Batch #{item.batch_id} · <b>{item.quantity}</b></div>)}</td><td>{row.status === 'PENDING_VERIFICATION' && <a className="btn" href="/approvals">Buka Approval Engine</a>}</td></tr>)}</tbody>
      </table>
    </Shell>
  );
}
