'use client';

import { useEffect, useMemo, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Product = {
  id: number;
  sku: string;
  name: string;
  base_unit: string;
};

type Batch = {
  id: number;
  product_id: number;
  batch_no: string;
  expired_at: string | null;
  created_at: string;
};

const initialForm = {
  product_id: 0,
  batch_no: '',
  expired_at: '',
};

function daysUntil(dateValue: string | null) {
  if (!dateValue) return null;
  const expiry = new Date(dateValue).getTime();
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  return Math.ceil((expiry - today.getTime()) / 86400000);
}

export default function BatchesPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [query, setQuery] = useState('');
  const [productID, setProductID] = useState(0);
  const [form, setForm] = useState(initialForm);
  const [editingBatch, setEditingBatch] = useState<Batch | null>(null);
  const [showDrawer, setShowDrawer] = useState(false);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  async function load(nextProductID = productID) {
    const [productRows, batchRows] = await Promise.all([
      api('/products'),
      api(nextProductID ? `/batches?product_id=${nextProductID}` : '/batches'),
    ]);
    setProducts(productRows);
    setBatches(batchRows);
    setForm((current) => ({ ...current, product_id: current.product_id || productRows[0]?.id || 0 }));
  }

  useEffect(() => {
    load().catch(() => {
      location.href = '/login';
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function changeProduct(nextProductID: number) {
    setProductID(nextProductID);
    await load(nextProductID);
  }

  function productName(productIDValue: number) {
    const product = products.find((item) => item.id === productIDValue);
    return product ? `${product.name} (${product.sku})` : `Product #${productIDValue}`;
  }

  function formatDateInput(value: string | null) {
    if (!value) return '';
    return value.slice(0, 10);
  }

  function openCreate() {
    setError('');
    setEditingBatch(null);
    setForm({ ...initialForm, product_id: products[0]?.id || 0 });
    setShowDrawer(true);
  }

  function openEdit(batch: Batch) {
    setError('');
    setEditingBatch(batch);
    setForm({
      product_id: batch.product_id,
      batch_no: batch.batch_no,
      expired_at: formatDateInput(batch.expired_at),
    });
    setShowDrawer(true);
  }

  async function saveBatch() {
    setError('');
    if (!form.product_id) return setError('Produk wajib dipilih');
    try {
      setSaving(true);
      await api(editingBatch ? `/batches/${editingBatch.id}` : '/batches', {
        method: editingBatch ? 'PUT' : 'POST',
        body: JSON.stringify({
          product_id: Number(form.product_id),
          batch_no: form.batch_no.trim().toUpperCase(),
          expired_at: form.expired_at,
        }),
      });
      setShowDrawer(false);
      setEditingBatch(null);
      setForm({ ...initialForm, product_id: products[0]?.id || 0 });
      await load(productID);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal simpan batch');
    } finally {
      setSaving(false);
    }
  }

  async function deleteBatch(batch: Batch) {
    if (!confirm(`Hapus batch ${batch.batch_no || `#${batch.id}`}?`)) return;
    setError('');
    try {
      await api(`/batches/${batch.id}`, { method: 'DELETE' });
      await load(productID);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal hapus batch');
    }
  }

  const filteredBatches = useMemo(() => {
    const needle = query.trim().toLowerCase();
    if (!needle) return batches;
    return batches.filter((batch) => `${batch.batch_no} ${productName(batch.product_id)}`.toLowerCase().includes(needle));
  }, [batches, query, products]);

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Batches & Expiry</h1>
          <p>Daftar batch dari penerimaan barang untuk kontrol FEFO, expiry, damage, dan stock opname.</p>
        </div>
        <button className="btn" onClick={openCreate}>Tambah Batch</button>
      </div>

      {error && <p className="error">{error}</p>}

      <div className="toolbar">
        <input className="input" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Cari batch atau produk" />
        <select className="input" value={productID} onChange={(e) => changeProduct(Number(e.target.value))}>
          <option value={0}>Semua produk</option>
          {products.map((product) => <option key={product.id} value={product.id}>{product.name} ({product.sku})</option>)}
        </select>
        <span className="muted">{filteredBatches.length} batch</span>
      </div>

      <table className="table">
        <thead><tr><th>Batch No</th><th>Product</th><th>Expired</th><th>Status Expiry</th><th>Created</th><th>Aksi</th></tr></thead>
        <tbody>
          {filteredBatches.map((batch) => {
            const days = daysUntil(batch.expired_at);
            const expired = days !== null && days < 0;
            const warning = days !== null && days >= 0 && days <= 30;
            return (
              <tr key={batch.id}>
                <td><span className="badge">{batch.batch_no || `Batch #${batch.id}`}</span></td>
                <td>{productName(batch.product_id)}</td>
                <td>{batch.expired_at ? new Date(batch.expired_at).toLocaleDateString('id-ID') : '-'}</td>
                <td>
                  {days === null && <span className="badge">Tanpa expiry</span>}
                  {expired && <span className="badge danger">Expired</span>}
                  {warning && <span className="badge warning">{days} hari lagi</span>}
                  {!expired && !warning && days !== null && <span className="badge success">Aman</span>}
                </td>
                <td>{new Date(batch.created_at).toLocaleString('id-ID')}</td>
                <td>
                  <div className="row-actions">
                    <button className="btn secondary" onClick={() => openEdit(batch)}>Edit</button>
                    <button className="btn secondary" onClick={() => deleteBatch(batch)}>Delete</button>
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>

      {showDrawer && (
        <div className="modal-backdrop">
          <section className="drawer">
            <div className="drawer-head">
              <h2>{editingBatch ? 'Edit Batch' : 'Tambah Batch'}</h2>
              <button className="icon-btn" onClick={() => setShowDrawer(false)} aria-label="Tutup">x</button>
            </div>
            <div className="field">
              <label>Product</label>
              <select value={form.product_id} onChange={(e) => setForm({ ...form, product_id: Number(e.target.value) })}>
                <option value={0}>Pilih produk</option>
                {products.map((product) => <option key={product.id} value={product.id}>{product.name} ({product.sku})</option>)}
              </select>
            </div>
            <div className="field">
              <label>Batch No</label>
              <input value={form.batch_no} onChange={(e) => setForm({ ...form, batch_no: e.target.value })} placeholder="Contoh: BATCH-001" />
            </div>
            <div className="field">
              <label>Expired Date</label>
              <input type="date" value={form.expired_at} onChange={(e) => setForm({ ...form, expired_at: e.target.value })} />
            </div>
            <button className="btn" onClick={saveBatch} disabled={saving}>{saving ? 'Menyimpan...' : 'Simpan Batch'}</button>
          </section>
        </div>
      )}
    </Shell>
  );
}
