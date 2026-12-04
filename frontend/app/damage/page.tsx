'use client';

import { useEffect, useMemo, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Store = { id: number; name: string; code: string };
type Product = { id: number; sku: string; name: string };
type Inv = { product_id: number; batch_id: number; quantity: number };
type Row = { id: number; damage_no: string; store_id: number; reason: string; status: string; items: { product_id: number; batch_id: number; quantity: number }[] };
type ItemForm = { product_id: number; batch_id: number; quantity: number };

const emptyItem = (productID = 0): ItemForm => ({ product_id: productID, batch_id: 0, quantity: 1 });

export default function Page() {
  const [rows, setRows] = useState<Row[]>([]);
  const [stores, setStores] = useState<Store[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [inv, setInv] = useState<Inv[]>([]);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);
  const [form, setForm] = useState({ store_id: 0, reason: '', evidence_url: '', items: [emptyItem()] });

  async function load() {
    const [damageRows, storeRows, productRows] = await Promise.all([api('/damages'), api('/stores'), api('/products')]);
    setRows(damageRows);
    setStores(storeRows);
    setProducts(productRows);
    setForm((current) => ({ ...current, store_id: current.store_id || storeRows[0]?.id || 0, items: current.items.map((item) => ({ ...item, product_id: item.product_id || productRows[0]?.id || 0 })) }));
  }

  useEffect(() => {
    load().catch(() => {
      location.href = '/login';
    });
  }, []);

  useEffect(() => {
    if (!form.store_id) return;
    api(`/inventory?location_type=STORE&location_id=${form.store_id}`).then(setInv).catch(() => setInv([]));
  }, [form.store_id]);

  const stockByProduct = useMemo(() => inv.reduce<Record<number, Inv[]>>((acc, stock) => {
    acc[stock.product_id] = [...(acc[stock.product_id] || []), stock];
    return acc;
  }, {}), [inv]);

  function productName(productID: number) {
    const product = products.find((item) => item.id === productID);
    return product ? `${product.name} (${product.sku})` : `Product #${productID}`;
  }

  function updateItem(index: number, next: Partial<ItemForm>) {
    setForm((current) => ({
      ...current,
      items: current.items.map((item, itemIndex) => itemIndex === index ? { ...item, ...next, ...(next.product_id !== undefined ? { batch_id: 0 } : {}) } : item),
    }));
  }

  async function create() {
    setError('');
    const items = form.items.map((item) => ({ product_id: Number(item.product_id), batch_id: Number(item.batch_id), quantity: Number(item.quantity) }));
    if (!form.store_id || !form.reason.trim()) return setError('Store dan reason wajib diisi');
    if (items.some((item) => !item.product_id || !item.batch_id || item.quantity < 1)) return setError('Produk, batch, dan quantity wajib diisi untuk semua item');

    setSaving(true);
    try {
      await api('/damages', { method: 'POST', body: JSON.stringify({ store_id: Number(form.store_id), reason: form.reason, evidence_url: form.evidence_url, items }) });
      setForm({ store_id: form.store_id, reason: '', evidence_url: '', items: [emptyItem(products[0]?.id || 0)] });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal membuat damage report');
    } finally {
      setSaving(false);
    }
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Damage / Pecah / Expired</h1>
          <p>Report damage dibuat dari input store, batch, quantity, reason, dan evidence.</p>
        </div>
      </div>
      {error && <p className="error">{error}</p>}
      <section className="card" style={{ marginBottom: 18 }}>
        <h3>Buat Damage Report</h3>
        <div className="two-col">
          <div className="field">
            <label>Store</label>
            <select value={form.store_id} onChange={(e) => setForm({ ...form, store_id: Number(e.target.value) })}>
              <option value={0}>Pilih store</option>
              {stores.map((store) => <option key={store.id} value={store.id}>{store.name} ({store.code})</option>)}
            </select>
          </div>
          <div className="field">
            <label>Evidence URL</label>
            <input value={form.evidence_url} onChange={(e) => setForm({ ...form, evidence_url: e.target.value })} placeholder="https://..." />
          </div>
        </div>
        <div className="field">
          <label>Reason</label>
          <textarea value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} placeholder="Contoh: Produk pecah saat display" />
        </div>
        <table className="table compact">
          <thead><tr><th>Product</th><th>Batch Stock</th><th>Qty</th><th></th></tr></thead>
          <tbody>
            {form.items.map((item, index) => (
              <tr key={index}>
                <td>
                  <select value={item.product_id} onChange={(e) => updateItem(index, { product_id: Number(e.target.value) })}>
                    <option value={0}>Pilih produk</option>
                    {products.map((product) => <option key={product.id} value={product.id}>{product.name} ({product.sku})</option>)}
                  </select>
                </td>
                <td>
                  <select value={item.batch_id} onChange={(e) => updateItem(index, { batch_id: Number(e.target.value) })}>
                    <option value={0}>Pilih batch</option>
                    {(stockByProduct[item.product_id] || []).map((stock) => <option key={stock.batch_id} value={stock.batch_id}>Batch #{stock.batch_id} · stock {stock.quantity}</option>)}
                  </select>
                </td>
                <td><input type="number" min="1" value={item.quantity} onChange={(e) => updateItem(index, { quantity: Number(e.target.value) })} style={{ width: 100 }} /></td>
                <td><button className="btn secondary" onClick={() => setForm((current) => ({ ...current, items: current.items.length === 1 ? current.items : current.items.filter((_, itemIndex) => itemIndex !== index) }))}>Hapus</button></td>
              </tr>
            ))}
          </tbody>
        </table>
        <div className="actions" style={{ marginTop: 12 }}>
          <button className="btn secondary" onClick={() => setForm((current) => ({ ...current, items: [...current.items, emptyItem(products[0]?.id || 0)] }))}>Tambah Item</button>
          <button className="btn" onClick={create} disabled={saving}>{saving ? 'Menyimpan...' : 'Submit Damage'}</button>
        </div>
      </section>
      <table className="table">
        <thead><tr><th>No</th><th>Store</th><th>Reason</th><th>Items</th><th>Qty</th><th>Status</th><th>Aksi</th></tr></thead>
        <tbody>{rows.map((row) => <tr key={row.id}><td>{row.damage_no}</td><td>#{row.store_id}</td><td>{row.reason}</td><td>{row.items.map((item) => <div key={`${row.id}-${item.product_id}-${item.batch_id}`}>{productName(item.product_id)} · Batch #{item.batch_id}</div>)}</td><td>{row.items.reduce((sum, item) => sum + item.quantity, 0)}</td><td><span className="badge">{row.status}</span></td><td>{row.status === 'PENDING_APPROVAL' && <a className="btn" href="/approvals">Buka Approval Engine</a>}</td></tr>)}</tbody>
      </table>
    </Shell>
  );
}
