'use client';

import { useEffect, useMemo, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Supplier = { id: number; name: string };
type Warehouse = { id: number; name: string; code: string };
type Product = { id: number; sku: string; name: string; base_unit: string };
type Unit = { id: number; product_id: number; name: string; multiplier: number };
type Row = { id: number; receiving_no: string; supplier_id: number; warehouse_id: number; po_number: string; do_number: string; status: string; items: { product_id: number; batch_id: number; quantity: number }[] };
type ItemForm = { product_id: number; unit_id: number; quantity: number; batch_no: string; expired_at: string };

const emptyItem = (productID = 0): ItemForm => ({
  product_id: productID,
  unit_id: 0,
  quantity: 1,
  batch_no: '',
  expired_at: '',
});

export default function Page() {
  const [rows, setRows] = useState<Row[]>([]);
  const [suppliers, setSuppliers] = useState<Supplier[]>([]);
  const [warehouses, setWarehouses] = useState<Warehouse[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [units, setUnits] = useState<Unit[]>([]);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);
  const [form, setForm] = useState({ supplier_id: 0, warehouse_id: 0, po_number: '', do_number: '', items: [emptyItem()] });

  async function load() {
    const [receivingRows, supplierRows, warehouseRows, productRows, unitRows] = await Promise.all([
      api('/supplier-receivings'),
      api('/suppliers'),
      api('/warehouses'),
      api('/products'),
      api('/product-units'),
    ]);
    setRows(receivingRows);
    setSuppliers(supplierRows);
    setWarehouses(warehouseRows);
    setProducts(productRows);
    setUnits(unitRows);
    setForm((current) => ({
      ...current,
      supplier_id: current.supplier_id || supplierRows[0]?.id || 0,
      warehouse_id: current.warehouse_id || warehouseRows[0]?.id || 0,
      items: current.items.map((item) => ({ ...item, product_id: item.product_id || productRows[0]?.id || 0 })),
    }));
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
    return product ? `${product.name} (${product.sku})` : `Product #${productID}`;
  }

  function updateItem(index: number, next: Partial<ItemForm>) {
    setForm((current) => ({
      ...current,
      items: current.items.map((item, itemIndex) => {
        if (itemIndex !== index) return item;
        const merged = { ...item, ...next };
        if (next.product_id !== undefined) merged.unit_id = 0;
        return merged;
      }),
    }));
  }

  function addItem() {
    setForm((current) => ({ ...current, items: [...current.items, emptyItem(products[0]?.id || 0)] }));
  }

  function removeItem(index: number) {
    setForm((current) => ({ ...current, items: current.items.length === 1 ? current.items : current.items.filter((_, itemIndex) => itemIndex !== index) }));
  }

  async function create() {
    setError('');
    const items = form.items.map((item) => ({
      product_id: Number(item.product_id),
      quantity: Number(item.quantity),
      ...(Number(item.unit_id) ? { unit_id: Number(item.unit_id) } : {}),
      batch_no: item.batch_no.trim(),
      ...(item.expired_at ? { expired_at: new Date(item.expired_at).toISOString() } : {}),
    }));
    if (!form.supplier_id || !form.warehouse_id) return setError('Supplier dan gudang wajib dipilih');
    if (items.some((item) => !item.product_id || item.quantity < 1 || !item.batch_no)) return setError('Produk, quantity, dan batch no wajib diisi untuk semua item');

    setSaving(true);
    try {
      await api('/supplier-receivings', {
        method: 'POST',
        body: JSON.stringify({ supplier_id: Number(form.supplier_id), warehouse_id: Number(form.warehouse_id), po_number: form.po_number, do_number: form.do_number, items }),
      });
      setForm({ supplier_id: form.supplier_id, warehouse_id: form.warehouse_id, po_number: '', do_number: '', items: [emptyItem(products[0]?.id || 0)] });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal receiving');
    } finally {
      setSaving(false);
    }
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Supplier Receiving</h1>
          <p>Barang masuk supplier ke gudang dengan dokumen PO/DO, batch, expiry, dan unit request asli.</p>
        </div>
      </div>
      {error && <p className="error">{error}</p>}

      <section className="card" style={{ marginBottom: 18 }}>
        <div className="section-head">
          <div>
            <h3>Buat Receiving</h3>
            <p className="muted">Nomor PO dan DO tersimpan di transaksi receiving sebagai referensi dokumen supplier.</p>
          </div>
          <span className="badge">Supplier → Gudang</span>
        </div>
        <div className="two-col">
          <div className="field">
            <label>Supplier</label>
            <select value={form.supplier_id} onChange={(e) => setForm({ ...form, supplier_id: Number(e.target.value) })}>
              <option value={0}>Pilih supplier</option>
              {suppliers.map((supplier) => <option key={supplier.id} value={supplier.id}>{supplier.name}</option>)}
            </select>
          </div>
          <div className="field">
            <label>Gudang</label>
            <select value={form.warehouse_id} onChange={(e) => setForm({ ...form, warehouse_id: Number(e.target.value) })}>
              <option value={0}>Pilih gudang</option>
              {warehouses.map((warehouse) => <option key={warehouse.id} value={warehouse.id}>{warehouse.name} ({warehouse.code})</option>)}
            </select>
          </div>
          <div className="field">
            <label>PO Number</label>
            <input value={form.po_number} onChange={(e) => setForm({ ...form, po_number: e.target.value })} placeholder="PO-..." />
          </div>
          <div className="field">
            <label>DO Number</label>
            <input value={form.do_number} onChange={(e) => setForm({ ...form, do_number: e.target.value })} placeholder="DO-..." />
          </div>
        </div>

        <table className="table compact">
          <thead><tr><th>Product</th><th>Unit</th><th>Qty</th><th>Batch No</th><th>Expired</th><th></th></tr></thead>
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
                  <select value={item.unit_id} onChange={(e) => updateItem(index, { unit_id: Number(e.target.value) })}>
                    <option value={0}>{products.find((product) => product.id === item.product_id)?.base_unit || 'Base unit'}</option>
                    {(unitsByProduct[item.product_id] || []).map((unit) => <option key={unit.id} value={unit.id}>{unit.name} x{unit.multiplier}</option>)}
                  </select>
                </td>
                <td><input type="number" min="1" value={item.quantity} onChange={(e) => updateItem(index, { quantity: Number(e.target.value) })} style={{ width: 90 }} /></td>
                <td><input value={item.batch_no} onChange={(e) => updateItem(index, { batch_no: e.target.value })} placeholder="Batch no" /></td>
                <td><input type="date" value={item.expired_at} onChange={(e) => updateItem(index, { expired_at: e.target.value })} /></td>
                <td><button className="btn secondary" onClick={() => removeItem(index)}>Hapus</button></td>
              </tr>
            ))}
          </tbody>
        </table>
        <div className="actions" style={{ marginTop: 12 }}>
          <button className="btn secondary" onClick={addItem}>Tambah Item</button>
          <button className="btn" onClick={create} disabled={saving}>{saving ? 'Menyimpan...' : 'Submit Receiving'}</button>
        </div>
      </section>

      <table className="table">
        <thead><tr><th>No</th><th>Supplier</th><th>Gudang</th><th>Dokumen</th><th>Items</th><th>Base Qty</th><th>Status</th></tr></thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id}>
              <td>{row.receiving_no}</td>
              <td>#{row.supplier_id}</td>
              <td>#{row.warehouse_id}</td>
              <td>
                <div>PO: <b>{row.po_number || '-'}</b></div>
                <div>DO: <b>{row.do_number || '-'}</b></div>
              </td>
              <td>{row.items.map((item) => <div key={`${row.id}-${item.product_id}-${item.batch_id}`}>{productName(item.product_id)} · Batch #{item.batch_id}</div>)}</td>
              <td>{row.items.reduce((sum, item) => sum + item.quantity, 0)}</td>
              <td><span className="badge success">{row.status}</span></td>
            </tr>
          ))}
        </tbody>
      </table>
    </Shell>
  );
}
