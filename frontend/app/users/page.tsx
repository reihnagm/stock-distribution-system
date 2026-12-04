'use client';
import { useEffect, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type User = {
  id: number;
  name: string;
  email: string;
  role: string;
  store_id: number | null;
  is_active: boolean;
  last_login_at: string | null;
  created_at: string;
};
type Store = { id: number; name: string; code: string };
type Role = { id: number; name: string };

export default function UsersPage() {
  const [users, setUsers] = useState<User[]>([]);
  const [stores, setStores] = useState<Store[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [search, setSearch] = useState('');
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [error, setError] = useState('');
  const [form, setForm] = useState({
    name: '',
    email: '',
    password: '',
    role: 'STORE_STAFF',
    store_id: '1',
  });
  async function load(p = page) {
    try {
      setError('');
      const [u, s, r] = await Promise.all([
        api(`/users?page=${p}&limit=10&search=${encodeURIComponent(search)}`),
        api('/stores'),
        api('/roles'),
      ]);
      setUsers(u.items);
      setTotal(u.meta.total);
      setStores(s);
      setRoles(r);
    } catch (e) {
      setError((e as Error).message);
    }
  }
  useEffect(() => {
    load(1);
  }, []);
  async function create() {
    try {
      if (!form.name.trim() || !form.email.trim() || !form.password.trim()) {
        setError('Nama, email, dan password wajib diisi');
        return;
      }
      await api('/users', {
        method: 'POST',
        body: JSON.stringify({
          ...form,
          store_id: form.store_id ? Number(form.store_id) : null,
          is_active: true,
        }),
      });
      setForm({ ...form, name: '', email: '', password: '' });
      setPage(1);
      load(1);
    } catch (e) {
      setError((e as Error).message);
    }
  }
  async function toggle(id: number) {
    try {
      await api(`/users/${id}/toggle-active`, { method: 'POST' });
      load();
    } catch (e) {
      setError((e as Error).message);
    }
  }
  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>User Management</h1>
        </div>
      </div>
      {error && <div className="error">{error}</div>}
      <div className="two-col">
        <div className="card">
          <h3>Buat user</h3>
          <div className="field">
            <label>Nama</label>
            <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="Nama user" />
          </div>
          <div className="field">
            <label>Email</label>
            <input
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              placeholder="email@company.com"
            />
          </div>
          <div className="field">
            <label>Password</label>
            <input
              type="password"
              value={form.password}
              onChange={(e) => setForm({ ...form, password: e.target.value })}
              placeholder="Password awal"
            />
          </div>
          <div className="field">
            <label>Role</label>
            <select value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value })}>
              {roles.map((r) => (
                <option key={r.id}>{r.name}</option>
              ))}
            </select>
          </div>
          <div className="field">
            <label>Store</label>
            <select
              value={form.store_id}
              onChange={(e) => setForm({ ...form, store_id: e.target.value })}
            >
              <option value="">Tanpa store</option>
              {stores.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.code} - {s.name}
                </option>
              ))}
            </select>
          </div>
          <button className="btn" onClick={create}>
            Create User
          </button>
        </div>
        <div className="card">
          <h3>Search</h3>
          <div className="actions">
            <input
              className="input"
              placeholder="nama / email"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
            <button
              className="btn"
              onClick={() => {
                setPage(1);
                load(1);
              }}
            >
              Cari
            </button>
          </div>
          <p>
            Total user: <b>{total}</b>
          </p>
        </div>
      </div>
      <table className="table" style={{ marginTop: 16 }}>
        <thead>
          <tr>
            <th>User</th>
            <th>Role</th>
            <th>Store</th>
            <th>Status</th>
            <th>Last Login</th>
            <th>Aksi</th>
          </tr>
        </thead>
        <tbody>
          {users.map((u) => (
            <tr key={u.id}>
              <td>
                <b>{u.name}</b>
                <div className="muted">{u.email}</div>
              </td>
              <td>
                <span className="badge">{u.role}</span>
              </td>
              <td>{stores.find((s) => s.id === u.store_id)?.code ?? '-'}</td>
              <td>
                <span className={`badge ${u.is_active ? 'success' : ''}`}>
                  {u.is_active ? 'ACTIVE' : 'INACTIVE'}
                </span>
              </td>
              <td>{u.last_login_at ? new Date(u.last_login_at).toLocaleString('id-ID') : '-'}</td>
              <td>
                <button className="btn secondary" onClick={() => toggle(u.id)}>
                  {u.is_active ? 'Deactivate' : 'Activate'}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <div className="actions" style={{ marginTop: 14 }}>
        <button
          className="btn secondary"
          disabled={page <= 1}
          onClick={() => {
            const p = page - 1;
            setPage(p);
            load(p);
          }}
        >
          Prev
        </button>
        <span>Page {page}</span>
        <button
          className="btn secondary"
          disabled={page * 10 >= total}
          onClick={() => {
            const p = page + 1;
            setPage(p);
            load(p);
          }}
        >
          Next
        </button>
      </div>
    </Shell>
  );
}
