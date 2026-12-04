'use client';

import { useEffect, useMemo, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Store = {
  id: number;
  name: string;
  code: string;
  created_at: string;
};

type StoreForm = {
  name: string;
  code: string;
};

const initialForm: StoreForm = {
  name: '',
  code: '',
};

export default function StoresPage() {
  const [stores, setStores] = useState<Store[]>([]);
  const [query, setQuery] = useState('');
  const [form, setForm] = useState<StoreForm>(initialForm);
  const [editingStore, setEditingStore] = useState<Store | null>(null);
  const [showDrawer, setShowDrawer] = useState(false);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  async function load() {
    setStores(await api('/stores'));
  }

  useEffect(() => {
    load().catch(() => {
      location.href = '/login';
    });
  }, []);

  const filteredStores = useMemo(() => {
    const needle = query.trim().toLowerCase();
    if (!needle) return stores;
    return stores.filter((store) => `${store.code} ${store.name}`.toLowerCase().includes(needle));
  }, [stores, query]);

  function openCreate() {
    setError('');
    setEditingStore(null);
    setForm(initialForm);
    setShowDrawer(true);
  }

  function openEdit(store: Store) {
    setError('');
    setEditingStore(store);
    setForm({ name: store.name, code: store.code });
    setShowDrawer(true);
  }

  async function submitStore() {
    setError('');
    const name = form.name.trim();
    const code = form.code.trim().toUpperCase();
    if (!name || !code) return setError('Nama dan kode store wajib diisi');
    try {
      setSaving(true);
      const path = editingStore ? `/stores/${editingStore.id}` : '/stores';
      await api(path, {
        method: editingStore ? 'PUT' : 'POST',
        body: JSON.stringify({ name, code }),
      });
      setShowDrawer(false);
      setEditingStore(null);
      setForm(initialForm);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal simpan store');
    } finally {
      setSaving(false);
    }
  }

  async function deleteStore(store: Store) {
    if (!confirm(`Hapus store ${store.name}?`)) return;
    setError('');
    try {
      await api(`/stores/${store.id}`, { method: 'DELETE' });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal hapus store');
    }
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Stores</h1>
          <p>Kelola kode dan nama store untuk request, transfer, opname, dan user store.</p>
        </div>
        <button className="btn" onClick={openCreate}>Tambah Store</button>
      </div>

      {error && <p className="error">{error}</p>}

      <div className="toolbar">
        <input className="input" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Cari kode atau nama store" />
        <span className="muted">{filteredStores.length} store</span>
      </div>

      <table className="table">
        <thead><tr><th>Kode</th><th>Nama Store</th><th>Created</th><th>Aksi</th></tr></thead>
        <tbody>
          {filteredStores.map((store) => (
            <tr key={store.id}>
              <td><span className="badge">{store.code}</span></td>
              <td>{store.name}</td>
              <td>{new Date(store.created_at).toLocaleString('id-ID')}</td>
              <td>
                <div className="row-actions">
                  <button className="btn secondary" onClick={() => openEdit(store)}>Edit</button>
                  <button className="btn secondary" onClick={() => deleteStore(store)}>Delete</button>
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
              <h2>{editingStore ? 'Edit Store' : 'Tambah Store'}</h2>
              <button className="icon-btn" onClick={() => setShowDrawer(false)} aria-label="Tutup">x</button>
            </div>
            <div className="field">
              <label>Kode Store</label>
              <input value={form.code} onChange={(e) => setForm({ ...form, code: e.target.value })} placeholder="Contoh: ST-005" />
            </div>
            <div className="field">
              <label>Nama Store</label>
              <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="Contoh: Store 5" />
            </div>
            <button className="btn" onClick={submitStore} disabled={saving}>{saving ? 'Menyimpan...' : 'Simpan Store'}</button>
          </section>
        </div>
      )}
    </Shell>
  );
}
