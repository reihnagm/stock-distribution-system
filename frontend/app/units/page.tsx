'use client';

import { useEffect, useMemo, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Unit = { id: number; product_id: number; name: string; multiplier: number };
type Product = { id: number; sku: string; name: string; base_unit: string };

export default function Page() {
  const [units, setUnits] = useState<Unit[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [error, setError] = useState('');
  const [result, setResult] = useState<Record<string, unknown> | null>(null);
  const [form, setForm] = useState({ product_id: 0, name: '', multiplier: 1 });
  const [convertForm, setConvertForm] = useState({ product_id: 0, unit_id: 0, quantity: 1 });
  const [editingUnit, setEditingUnit] = useState<Unit | null>(null);

  async function load() {
    const [unitRows, productRows] = await Promise.all([api('/product-units'), api('/products')]);
    setUnits(unitRows);
    setProducts(productRows);
    setForm((current) => ({ ...current, product_id: current.product_id || productRows[0]?.id || 0 }));
    setConvertForm((current) => ({ ...current, product_id: current.product_id || productRows[0]?.id || 0 }));
  }

  useEffect(() => {
    load().catch(() => {
      location.href = '/login';
    });
  }, []);

  const unitsByProduct = useMemo(() => units.reduce<Record<number, Unit[]>>((acc, unit) => {
    acc[unit.product_id] = [...(acc[unit.product_id] || []), unit];
    return acc;
  }, {}), [units]);

  function productName(productID: number) {
    const product = products.find((item) => item.id === productID);
    return product ? product.name : `Product #${productID}`;
  }

  async function saveUnit() {
    setError('');
    if (!form.product_id || !form.name.trim() || Number(form.multiplier) < 1) return setError('Produk, nama unit, dan multiplier wajib diisi');
    try {
      await api(editingUnit ? `/product-units/${editingUnit.id}` : '/product-units', {
        method: editingUnit ? 'PUT' : 'POST',
        body: JSON.stringify({ product_id: Number(form.product_id), name: form.name.trim().toUpperCase(), multiplier: Number(form.multiplier) }),
      });
      setForm({ product_id: form.product_id, name: '', multiplier: 1 });
      setEditingUnit(null);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal simpan unit');
    }
  }

  function editUnit(unit: Unit) {
    setError('');
    setEditingUnit(unit);
    setForm({ product_id: unit.product_id, name: unit.name, multiplier: unit.multiplier });
  }

  async function deleteUnit(unit: Unit) {
    if (!confirm(`Hapus unit ${unit.name}?`)) return;
    setError('');
    try {
      await api(`/product-units/${unit.id}`, { method: 'DELETE' });
      if (editingUnit?.id === unit.id) setEditingUnit(null);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal hapus unit');
    }
  }

  async function convert() {
    setError('');
    if (!convertForm.product_id || Number(convertForm.quantity) < 1) return setError('Produk dan quantity wajib diisi');
    try {
      setResult(await api('/product-units/convert', { method: 'POST', body: JSON.stringify({ product_id: Number(convertForm.product_id), unit_id: Number(convertForm.unit_id), quantity: Number(convertForm.quantity) }) }));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal convert unit');
    }
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Unit & Conversion</h1>
          <p>Unit produk dibuat dari input produk, nama unit, multiplier, lalu bisa dites konversi ke base unit.</p>
        </div>
      </div>
      {error && <p className="error">{error}</p>}
      <section className="card" style={{ marginBottom: 18 }}>
        <h3>{editingUnit ? 'Edit Unit Produk' : 'Tambah Unit Produk'}</h3>
        <div className="two-col">
          <div className="field">
            <label>Product</label>
            <select value={form.product_id} onChange={(e) => setForm({ ...form, product_id: Number(e.target.value) })}>
              <option value={0}>Pilih produk</option>
              {products.map((product) => <option key={product.id} value={product.id}>{product.name} ({product.sku})</option>)}
            </select>
          </div>
          <div className="field">
            <label>Nama Unit</label>
            <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="Contoh: DUS, KARTON" />
          </div>
          <div className="field">
            <label>Multiplier ke Base Unit</label>
            <input type="number" min="1" value={form.multiplier} onChange={(e) => setForm({ ...form, multiplier: Number(e.target.value) })} />
          </div>
        </div>
        <div className="row-actions">
          <button className="btn" onClick={saveUnit}>Simpan Unit</button>
          {editingUnit && <button className="btn secondary" onClick={() => { setEditingUnit(null); setForm({ product_id: form.product_id, name: '', multiplier: 1 }); }}>Batal Edit</button>}
        </div>
      </section>

      <section className="card" style={{ marginBottom: 18 }}>
        <h3>Convert Unit</h3>
        <div className="two-col">
          <div className="field">
            <label>Product</label>
            <select value={convertForm.product_id} onChange={(e) => setConvertForm({ product_id: Number(e.target.value), unit_id: 0, quantity: convertForm.quantity })}>
              <option value={0}>Pilih produk</option>
              {products.map((product) => <option key={product.id} value={product.id}>{product.name} ({product.sku})</option>)}
            </select>
          </div>
          <div className="field">
            <label>Unit</label>
            <select value={convertForm.unit_id} onChange={(e) => setConvertForm({ ...convertForm, unit_id: Number(e.target.value) })}>
              <option value={0}>{products.find((product) => product.id === convertForm.product_id)?.base_unit || 'Base unit'}</option>
              {(unitsByProduct[convertForm.product_id] || []).map((unit) => <option key={unit.id} value={unit.id}>{unit.name} x{unit.multiplier}</option>)}
            </select>
          </div>
          <div className="field">
            <label>Quantity</label>
            <input type="number" min="1" value={convertForm.quantity} onChange={(e) => setConvertForm({ ...convertForm, quantity: Number(e.target.value) })} />
          </div>
        </div>
        <button className="btn" onClick={convert}>Convert</button>
        {result && <pre>{JSON.stringify(result, null, 2)}</pre>}
      </section>

      <table className="table">
        <thead><tr><th>Product</th><th>Unit</th><th>Multiplier</th><th>Base Unit</th><th>Aksi</th></tr></thead>
        <tbody>{units.map((unit) => <tr key={unit.id}><td>{productName(unit.product_id)}</td><td>{unit.name}</td><td>{unit.multiplier}</td><td>{products.find((product) => product.id === unit.product_id)?.base_unit}</td><td><div className="row-actions"><button className="btn secondary" onClick={() => editUnit(unit)}>Edit</button><button className="btn secondary" onClick={() => deleteUnit(unit)}>Delete</button></div></td></tr>)}</tbody>
      </table>
    </Shell>
  );
}
