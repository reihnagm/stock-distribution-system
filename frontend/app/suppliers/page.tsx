'use client';

import { useEffect, useMemo, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Supplier = {
  id: number;
  name: string;
  created_at: string;
};

const initialForm = { name: '' };

export default function SuppliersPage() {
  const [suppliers, setSuppliers] = useState<Supplier[]>([]);
  const [query, setQuery] = useState('');
  const [form, setForm] = useState(initialForm);
  const [editingSupplier, setEditingSupplier] = useState<Supplier | null>(null);
  const [showDrawer, setShowDrawer] = useState(false);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  async function load() {
    setSuppliers(await api('/suppliers'));
  }

  useEffect(() => {
    load().catch(() => {
      location.href = '/login';
    });
  }, []);

  const filteredSuppliers = useMemo(() => {
    const needle = query.trim().toLowerCase();
    if (!needle) return suppliers;
    return suppliers.filter((supplier) => supplier.name.toLowerCase().includes(needle));
  }, [suppliers, query]);

  function openCreate() {
    setError('');
    setEditingSupplier(null);
    setForm(initialForm);
    setShowDrawer(true);
  }

  function openEdit(supplier: Supplier) {
    setError('');
    setEditingSupplier(supplier);
    setForm({ name: supplier.name });
    setShowDrawer(true);
  }

  async function submitSupplier() {
    setError('');
    const name = form.name.trim();
    if (!name) return setError('Nama supplier wajib diisi');
    try {
      setSaving(true);
      await api(editingSupplier ? `/suppliers/${editingSupplier.id}` : '/suppliers', {
        method: editingSupplier ? 'PUT' : 'POST',
        body: JSON.stringify({ name }),
      });
      setShowDrawer(false);
      setEditingSupplier(null);
      setForm(initialForm);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal simpan supplier');
    } finally {
      setSaving(false);
    }
  }

  async function deleteSupplier(supplier: Supplier) {
    if (!confirm(`Hapus supplier ${supplier.name}?`)) return;
    setError('');
    try {
      await api(`/suppliers/${supplier.id}`, { method: 'DELETE' });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal hapus supplier');
    }
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Suppliers</h1>
          <p>Master supplier untuk penerimaan barang supplier ke gudang pusat.</p>
        </div>
        <button className="btn" onClick={openCreate}>Tambah Supplier</button>
      </div>

      {error && <p className="error">{error}</p>}

      <div className="toolbar">
        <input className="input" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Cari nama supplier" />
        <span className="muted">{filteredSuppliers.length} supplier</span>
      </div>

      <table className="table">
        <thead><tr><th>ID</th><th>Nama Supplier</th><th>Created</th><th>Aksi</th></tr></thead>
        <tbody>
          {filteredSuppliers.map((supplier) => (
            <tr key={supplier.id}>
              <td><span className="badge">#{supplier.id}</span></td>
              <td>{supplier.name}</td>
              <td>{new Date(supplier.created_at).toLocaleString('id-ID')}</td>
              <td>
                <div className="row-actions">
                  <button className="btn secondary" onClick={() => openEdit(supplier)}>Edit</button>
                  <button className="btn secondary" onClick={() => deleteSupplier(supplier)}>Delete</button>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {showDrawer && (
        <div className="modal-backdrop">
          <section className="drawer">
            <div className="drawer-head">
              <h2>{editingSupplier ? 'Edit Supplier' : 'Tambah Supplier'}</h2>
              <button className="icon-btn" onClick={() => setShowDrawer(false)} aria-label="Tutup">x</button>
            </div>
            <div className="field">
              <label>Nama Supplier</label>
              <input value={form.name} onChange={(e) => setForm({ name: e.target.value })} placeholder="Contoh: PT Sumber Mineral" />
            </div>
            <button className="btn" onClick={submitSupplier} disabled={saving}>{saving ? 'Menyimpan...' : 'Simpan Supplier'}</button>
          </section>
        </div>
      )}
    </Shell>
  );
}
