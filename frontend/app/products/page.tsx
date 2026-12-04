'use client';

import { useEffect, useMemo, useState } from 'react';
import { Shell } from '@/components/Shell';
import { api } from '@/lib/api';

type Product = {
  id: number;
  sku: string;
  name: string;
  base_unit: string;
  min_stock: number;
  created_at: string;
};

type Unit = {
  id: number;
  product_id: number;
  name: string;
  multiplier: number;
};

type ProductForm = {
  sku: string;
  name: string;
  base_unit: string;
  min_stock: number;
};

const initialProductForm: ProductForm = {
  sku: '',
  name: '',
  base_unit: 'PCS',
  min_stock: 0,
};

const initialUnitForm = {
  name: '',
  multiplier: 1,
};

export default function ProductsPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [units, setUnits] = useState<Unit[]>([]);
  const [query, setQuery] = useState('');
  const [productForm, setProductForm] = useState<ProductForm>(initialProductForm);
  const [unitForm, setUnitForm] = useState(initialUnitForm);
  const [editingProduct, setEditingProduct] = useState<Product | null>(null);
  const [editingUnit, setEditingUnit] = useState<Unit | null>(null);
  const [unitProduct, setUnitProduct] = useState<Product | null>(null);
  const [showProductDrawer, setShowProductDrawer] = useState(false);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  async function load() {
    const [productRows, unitRows] = await Promise.all([api('/products'), api('/product-units')]);
    setProducts(productRows);
    setUnits(unitRows);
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

  const filteredProducts = useMemo(() => {
    const needle = query.trim().toLowerCase();
    if (!needle) return products;
    return products.filter((product) => `${product.sku} ${product.name} ${product.base_unit}`.toLowerCase().includes(needle));
  }, [products, query]);

  function openCreate() {
    setError('');
    setEditingProduct(null);
    setProductForm(initialProductForm);
    setShowProductDrawer(true);
  }

  function openEdit(product: Product) {
    setError('');
    setEditingProduct(product);
    setProductForm({
      sku: product.sku,
      name: product.name,
      base_unit: product.base_unit || 'PCS',
      min_stock: product.min_stock,
    });
    setShowProductDrawer(true);
  }

  function openUnit(product: Product) {
    setError('');
    setEditingUnit(null);
    setUnitProduct(product);
    setUnitForm(initialUnitForm);
  }

  function openEditUnit(product: Product, unit: Unit) {
    setError('');
    setEditingUnit(unit);
    setUnitProduct(product);
    setUnitForm({ name: unit.name, multiplier: unit.multiplier });
  }

  async function submitProduct() {
    setError('');
    const sku = productForm.sku.trim().toUpperCase();
    const name = productForm.name.trim();
    const baseUnit = productForm.base_unit.trim().toUpperCase() || 'PCS';
    const minStock = Number(productForm.min_stock);
    if (!sku || !name) return setError('SKU dan nama produk wajib diisi');
    if (minStock < 0) return setError('Minimum stock tidak boleh minus');
    try {
      setSaving(true);
      const path = editingProduct ? `/products/${editingProduct.id}` : '/products';
      await api(path, {
        method: editingProduct ? 'PUT' : 'POST',
        body: JSON.stringify({
          sku,
          name,
          base_unit: baseUnit,
          min_stock: minStock,
        }),
      });
      setShowProductDrawer(false);
      setProductForm(initialProductForm);
      setEditingProduct(null);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal simpan produk');
    } finally {
      setSaving(false);
    }
  }

  async function submitUnit() {
    if (!unitProduct) return;
    setError('');
    const name = unitForm.name.trim().toUpperCase();
    const multiplier = Number(unitForm.multiplier);
    if (!name || multiplier < 1) return setError('Nama unit dan multiplier wajib diisi');
    try {
      setSaving(true);
      await api(editingUnit ? `/product-units/${editingUnit.id}` : '/product-units', {
        method: editingUnit ? 'PUT' : 'POST',
        body: JSON.stringify({
          product_id: unitProduct.id,
          name,
          multiplier,
        }),
      });
      setUnitProduct(null);
      setEditingUnit(null);
      setUnitForm(initialUnitForm);
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal tambah unit');
    } finally {
      setSaving(false);
    }
  }

  async function removeProduct(product: Product) {
    if (!confirm(`Hapus product ${product.name}?`)) return;
    setError('');
    try {
      await api(`/products/${product.id}`, { method: 'DELETE' });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal hapus produk');
    }
  }

  async function removeUnit(unit: Unit) {
    if (!confirm(`Hapus unit ${unit.name}?`)) return;
    setError('');
    try {
      await api(`/product-units/${unit.id}`, { method: 'DELETE' });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal hapus unit');
    }
  }

  return (
    <Shell>
      <div className="page-head">
        <div>
          <h1>Products</h1>
          <p>Kelola SKU, nama produk, unit dasar, minimum stock, dan unit turunan.</p>
        </div>
        <button className="btn" onClick={openCreate}>Tambah Product</button>
      </div>

      {error && <p className="error">{error}</p>}

      <div className="toolbar">
        <input className="input" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Cari SKU, nama, atau base unit" />
        <span className="muted">{filteredProducts.length} product</span>
      </div>

      <table className="table">
        <thead><tr><th>SKU</th><th>Nama</th><th>Base Unit</th><th>Minimum Stock</th><th>Unit Turunan</th><th>Aksi</th></tr></thead>
        <tbody>
          {filteredProducts.map((product) => (
            <tr key={product.id}>
              <td><span className="badge">{product.sku}</span></td>
              <td>{product.name}</td>
              <td>{product.base_unit}</td>
              <td><span className={product.min_stock > 0 ? 'badge success' : 'badge'}>{product.min_stock}</span></td>
              <td>
                <div className="unit-list">
                  {(unitsByProduct[product.id] || []).length === 0 && <span className="muted">Belum ada</span>}
                  {(unitsByProduct[product.id] || []).map((unit) => <span className="badge" key={unit.id}>{unit.name} x{unit.multiplier}</span>)}
                </div>
              </td>
              <td>
                <div className="row-actions">
                  <button className="btn secondary" onClick={() => openEdit(product)}>Edit</button>
                  <button className="btn secondary" onClick={() => openUnit(product)}>Tambah Unit</button>
                  <button className="btn secondary" onClick={() => removeProduct(product)}>Delete</button>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {showProductDrawer && (
        <div className="modal-backdrop">
          <section className="drawer">
            <div className="drawer-head">
              <h2>{editingProduct ? 'Edit Product' : 'Tambah Product'}</h2>
              <button className="icon-btn" onClick={() => setShowProductDrawer(false)} aria-label="Tutup">x</button>
            </div>
            <div className="field">
              <label>SKU</label>
              <input value={productForm.sku} onChange={(e) => setProductForm({ ...productForm, sku: e.target.value })} placeholder="Contoh: AQUA-600" />
            </div>
            <div className="field">
              <label>Nama Product</label>
              <input value={productForm.name} onChange={(e) => setProductForm({ ...productForm, name: e.target.value })} placeholder="Contoh: Aqua 600ml" />
            </div>
            <div className="field">
              <label>Base Unit</label>
              <input value={productForm.base_unit} onChange={(e) => setProductForm({ ...productForm, base_unit: e.target.value })} placeholder="PCS, BOTOL, PACK" />
            </div>
            <div className="field">
              <label>Minimum Stock</label>
              <input type="number" min="0" value={productForm.min_stock} onChange={(e) => setProductForm({ ...productForm, min_stock: Number(e.target.value) })} />
            </div>
            <button className="btn" onClick={submitProduct} disabled={saving}>{saving ? 'Menyimpan...' : 'Simpan Product'}</button>
          </section>
        </div>
      )}

      {unitProduct && (
        <div className="modal-backdrop">
          <section className="drawer">
            <div className="drawer-head">
              <h2>{editingUnit ? 'Edit Unit' : 'Tambah Unit'}</h2>
              <button className="icon-btn" onClick={() => { setUnitProduct(null); setEditingUnit(null); }} aria-label="Tutup">x</button>
            </div>
            <p className="muted">{unitProduct.name} ({unitProduct.sku}) - base unit {unitProduct.base_unit}</p>
            <div className="field">
              <label>Nama Unit</label>
              <input value={unitForm.name} onChange={(e) => setUnitForm({ ...unitForm, name: e.target.value })} placeholder="Contoh: DUS, KARTON" />
            </div>
            <div className="field">
              <label>Multiplier ke Base Unit</label>
              <input type="number" min="1" value={unitForm.multiplier} onChange={(e) => setUnitForm({ ...unitForm, multiplier: Number(e.target.value) })} />
            </div>
            <button className="btn" onClick={submitUnit} disabled={saving}>{saving ? 'Menyimpan...' : 'Simpan Unit'}</button>
          </section>
        </div>
      )}

      {filteredProducts.some((product) => (unitsByProduct[product.id] || []).length > 0) && (
        <section className="card" style={{ marginTop: 18 }}>
          <h3>Aksi Unit Turunan</h3>
          <table className="table compact">
            <thead><tr><th>Product</th><th>Unit</th><th>Multiplier</th><th>Aksi</th></tr></thead>
            <tbody>
              {filteredProducts.flatMap((product) => (unitsByProduct[product.id] || []).map((unit) => (
                <tr key={unit.id}>
                  <td>{product.name}</td>
                  <td>{unit.name}</td>
                  <td>{unit.multiplier} {product.base_unit}</td>
                  <td>
                    <div className="row-actions">
                      <button className="btn secondary" onClick={() => openEditUnit(product, unit)}>Edit</button>
                      <button className="btn secondary" onClick={() => removeUnit(unit)}>Delete</button>
                    </div>
                  </td>
                </tr>
              )))}
            </tbody>
          </table>
        </section>
      )}
    </Shell>
  );
}
