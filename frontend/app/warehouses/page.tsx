'use client';

import { useEffect, useMemo, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Warehouse = {
  id: number;
  name: string;
  code: string;
  created_at: string;
};

type WarehouseForm = {
  name: string;
  code: string;
};

const initialForm: WarehouseForm = {
  name: '',
  code: '',
};

export default function WarehousesPage() {
  const [warehouses, setWarehouses] = useState<Warehouse[]>([]);
  const [query, setQuery] = useState('');
  const [form, setForm] = useState<WarehouseForm>(initialForm);
  const [editingWarehouse, setEditingWarehouse] = useState<Warehouse | null>(null);
  const [showDrawer, setShowDrawer] = useState(false);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  async function load() {
    setWarehouses(await api('/warehouses'));
  }

  useEffect(() => {
    load().catch(() => {
      location.href = '/login';
    });
  }, []);

  const filteredWarehouses = useMemo(() => {
    const needle = query.trim().toLowerCase();
    if (!needle) return warehouses;
    return warehouses.filter((warehouse) => `${warehouse.code} ${warehouse.name}`.toLowerCase().includes(needle));
  }, [warehouses, query]);

  function openCreate() {
    setError('');
    setEditingWarehouse(null);
    setForm(initialForm);
    setShowDrawer(true);
  }

  function openEdit(warehouse: Warehouse) {
    setError('');
    setEditingWarehouse(warehouse);
    setForm({ name: warehouse.name, code: warehouse.code });
    setShowDrawer(true);
  }

  async function submitWarehouse() {
    setError('');
    const name = form.name.trim();
    const code = form.code.trim().toUpperCase();
    if (!name || !code) return setError('Nama dan kode gudang wajib diisi');
    try {
      setSaving(true);
      const path = editingWarehouse ? `/warehouses/${editingWarehouse.id}` : '/warehouses';
      await api(path, {
        method: editingWarehouse ? 'PUT' : 'POST',
        body: JSON.stringify({ name, code }),
      });
      setShowDrawer(false);
      setEditingWarehouse(null);
      setForm(initialForm);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal simpan gudang');
    } finally {
      setSaving(false);
    }
  }

  async function deleteWarehouse(warehouse: Warehouse) {
    if (!confirm(`Hapus gudang ${warehouse.name}?`)) return;
    setError('');
    try {
      await api(`/warehouses/${warehouse.id}`, { method: 'DELETE' });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal hapus gudang');
    }
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Warehouses</h1>
          <p>Gudang pusat untuk penerimaan supplier, request approval, picking, dan transfer ke store.</p>
        </div>
        <button className="btn" onClick={openCreate}>Tambah Gudang</button>
      </div>

      {error && <p className="error">{error}</p>}

      <div className="toolbar">
        <input className="input" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Cari kode atau nama gudang" />
        <span className="muted">{filteredWarehouses.length} gudang</span>
      </div>

      <table className="table">
        <thead><tr><th>Kode</th><th>Nama Gudang</th><th>Created</th><th>Aksi</th></tr></thead>
        <tbody>
          {filteredWarehouses.map((warehouse) => (
            <tr key={warehouse.id}>
              <td><span className="badge">{warehouse.code}</span></td>
              <td>{warehouse.name}</td>
              <td>{new Date(warehouse.created_at).toLocaleString('id-ID')}</td>
              <td>
                <div className="row-actions">
                  <button className="btn secondary" onClick={() => openEdit(warehouse)}>Edit</button>
                  <button className="btn secondary" onClick={() => deleteWarehouse(warehouse)}>Delete</button>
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
              <h2>{editingWarehouse ? 'Edit Gudang' : 'Tambah Gudang'}</h2>
              <button className="icon-btn" onClick={() => setShowDrawer(false)} aria-label="Tutup">x</button>
            </div>
            <div className="field">
              <label>Kode Gudang</label>
              <input value={form.code} onChange={(e) => setForm({ ...form, code: e.target.value })} placeholder="Contoh: WH-002" />
            </div>
            <div className="field">
              <label>Nama Gudang</label>
              <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="Contoh: Gudang Pusat 2" />
            </div>
            <button className="btn" onClick={submitWarehouse} disabled={saving}>{saving ? 'Menyimpan...' : 'Simpan Gudang'}</button>
          </section>
        </div>
      )}
    </Shell>
  );
}
