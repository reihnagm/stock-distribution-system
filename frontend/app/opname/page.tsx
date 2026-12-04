'use client';

import { useEffect, useMemo, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type LocationType = 'STORE' | 'WAREHOUSE';
type Store = { id: number; name: string; code: string };
type Warehouse = { id: number; name: string; code: string };
type Product = { id: number; sku: string; name: string };
type Inv = { location_type: string; location_id: number; product_id: number; batch_id: number; quantity: number };
type Row = { id: number; opname_no: string; location_type: string; location_id: number; status: string; items: { system_qty: number; physical_qty: number; difference: number }[] };
type ItemForm = { product_id: number; batch_id: number; physical_qty: number };

const emptyItem = (productID = 0): ItemForm => ({ product_id: productID, batch_id: 0, physical_qty: 0 });

export default function Page() {
  const [rows, setRows] = useState<Row[]>([]);
  const [stores, setStores] = useState<Store[]>([]);
  const [warehouses, setWarehouses] = useState<Warehouse[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [inv, setInv] = useState<Inv[]>([]);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);
  const [form, setForm] = useState<{ location_type: LocationType; location_id: number; items: ItemForm[] }>({ location_type: 'STORE', location_id: 0, items: [emptyItem()] });

  async function load() {
    const [opnameRows, storeRows, warehouseRows, productRows] = await Promise.all([api('/stock-opnames'), api('/stores'), api('/warehouses'), api('/products')]);
    setRows(opnameRows);
    setStores(storeRows);
    setWarehouses(warehouseRows);
    setProducts(productRows);
    setForm((current) => ({ ...current, location_id: current.location_id || storeRows[0]?.id || 0, items: current.items.map((item) => ({ ...item, product_id: item.product_id || productRows[0]?.id || 0 })) }));
  }

  useEffect(() => {
    load().catch(() => {
      location.href = '/login';
    });
  }, []);

  useEffect(() => {
    if (!form.location_id) return;
    api(`/inventory?location_type=${form.location_type}&location_id=${form.location_id}`).then(setInv).catch(() => setInv([]));
  }, [form.location_type, form.location_id]);

  const stockByProduct = useMemo(() => inv.reduce<Record<number, Inv[]>>((acc, stock) => {
    acc[stock.product_id] = [...(acc[stock.product_id] || []), stock];
    return acc;
  }, {}), [inv]);

  const locations = form.location_type === 'STORE' ? stores : warehouses;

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
    const items = form.items.map((item) => ({ product_id: Number(item.product_id), batch_id: Number(item.batch_id), physical_qty: Number(item.physical_qty) }));
    if (!form.location_id) return setError('Lokasi wajib dipilih');
    if (items.some((item) => !item.product_id || !item.batch_id || item.physical_qty < 0)) return setError('Produk, batch, dan physical qty wajib diisi untuk semua item');

    setSaving(true);
    try {
      await api('/stock-opnames', { method: 'POST', body: JSON.stringify({ location_type: form.location_type, location_id: Number(form.location_id), items }) });
      setForm({ location_type: form.location_type, location_id: form.location_id, items: [emptyItem(products[0]?.id || 0)] });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal membuat stock opname');
    } finally {
      setSaving(false);
    }
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Stock Opname</h1>
          <p>Input physical stock per lokasi, produk, dan batch untuk menghitung selisih opname.</p>
        </div>
      </div>
      {error && <p className="error">{error}</p>}
      <section className="card" style={{ marginBottom: 18 }}>
        <h3>Buat Opname</h3>
        <div className="two-col">
          <div className="field">
            <label>Tipe Lokasi</label>
            <select value={form.location_type} onChange={(e) => setForm({ ...form, location_type: e.target.value as LocationType, location_id: 0, items: [emptyItem(products[0]?.id || 0)] })}>
              <option value="STORE">Store</option>
              <option value="WAREHOUSE">Gudang</option>
            </select>
          </div>
          <div className="field">
            <label>Lokasi</label>
            <select value={form.location_id} onChange={(e) => setForm({ ...form, location_id: Number(e.target.value), items: [emptyItem(products[0]?.id || 0)] })}>
              <option value={0}>Pilih lokasi</option>
              {locations.map((location) => <option key={location.id} value={location.id}>{location.name} ({location.code})</option>)}
            </select>
          </div>
        </div>
        <table className="table compact">
          <thead><tr><th>Product</th><th>Batch Stock</th><th>System Qty</th><th>Physical Qty</th><th></th></tr></thead>
          <tbody>{form.items.map((item, index) => {
            const stock = inv.find((row) => row.product_id === item.product_id && row.batch_id === item.batch_id);
            return <tr key={index}><td><select value={item.product_id} onChange={(e) => updateItem(index, { product_id: Number(e.target.value) })}><option value={0}>Pilih produk</option>{products.map((product) => <option key={product.id} value={product.id}>{product.name} ({product.sku})</option>)}</select></td><td><select value={item.batch_id} onChange={(e) => updateItem(index, { batch_id: Number(e.target.value), physical_qty: stockByProduct[item.product_id]?.find((row) => row.batch_id === Number(e.target.value))?.quantity || 0 })}><option value={0}>Pilih batch</option>{(stockByProduct[item.product_id] || []).map((stockRow) => <option key={stockRow.batch_id} value={stockRow.batch_id}>Batch #{stockRow.batch_id} · stock {stockRow.quantity}</option>)}</select></td><td>{stock?.quantity ?? 0}</td><td><input type="number" min="0" value={item.physical_qty} onChange={(e) => updateItem(index, { physical_qty: Number(e.target.value) })} style={{ width: 110 }} /></td><td><button className="btn secondary" onClick={() => setForm((current) => ({ ...current, items: current.items.length === 1 ? current.items : current.items.filter((_, itemIndex) => itemIndex !== index) }))}>Hapus</button></td></tr>;
          })}</tbody>
        </table>
        <div className="actions" style={{ marginTop: 12 }}>
          <button className="btn secondary" onClick={() => setForm((current) => ({ ...current, items: [...current.items, emptyItem(products[0]?.id || 0)] }))}>Tambah Item</button>
          <button className="btn" onClick={create} disabled={saving}>{saving ? 'Menyimpan...' : 'Submit Opname'}</button>
        </div>
      </section>
      <table className="table">
        <thead><tr><th>No</th><th>Lokasi</th><th>Items</th><th>Total Selisih</th><th>Status</th></tr></thead>
        <tbody>{rows.map((row) => <tr key={row.id}><td>{row.opname_no}</td><td>{row.location_type} #{row.location_id}</td><td>{row.items.length}</td><td>{row.items.reduce((sum, item) => sum + item.difference, 0)}</td><td><span className="badge success">{row.status}</span></td></tr>)}</tbody>
      </table>
    </Shell>
  );
}
