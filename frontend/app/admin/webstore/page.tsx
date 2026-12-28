"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { ChartBarIcon, PencilIcon, TrashIcon } from "@heroicons/react/24/outline";
import { apiFetch, formatLKR, WEBSTORE_API, type Product } from "@/lib/api";

const EMPTY_FORM = {
  name: "",
  description: "",
  category: "",
  price: "",
  stock: "",
  imageUrl: "",
};

export default function AdminWebstore() {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [search, setSearch] = useState("");
  const [form, setForm] = useState(EMPTY_FORM);
  const [editingId, setEditingId] = useState<number | null>(null);

  const load = useCallback(async (q = "") => {
    try {
      const url = q
        ? `${WEBSTORE_API}/products?search=${encodeURIComponent(q)}`
        : `${WEBSTORE_API}/products`;
      setProducts((await apiFetch<Product[]>(url)) || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load products");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    const t = setTimeout(() => load(search), 250);
    return () => clearTimeout(t);
  }, [search, load]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    try {
      const payload = {
        name: form.name,
        description: form.description,
        category: form.category,
        price: Number.parseFloat(form.price),
        stock: Number.parseInt(form.stock, 10),
        imageUrl: form.imageUrl,
      };
      await apiFetch(
        editingId ? `${WEBSTORE_API}/products/${editingId}` : `${WEBSTORE_API}/products`,
        { method: editingId ? "PUT" : "POST", body: JSON.stringify(payload) },
      );
      setForm(EMPTY_FORM);
      setEditingId(null);
      await load(search);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save product");
    }
  };

  const handleDelete = async (id: number) => {
    if (!confirm("Delete this product?")) return;
    try {
      await apiFetch(`${WEBSTORE_API}/products/${id}`, { method: "DELETE" });
      await load(search);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Delete failed");
    }
  };

  const lowStock = products.filter((p) => p.stock <= 5);

  return (
    <div className="mx-auto max-w-6xl space-y-8 p-8 text-[#D1D0C5]">
      <div className="flex flex-wrap items-center justify-between gap-4 border-b border-white/10 pb-6">
        <div>
          <h1 className="text-2xl font-light tracking-[0.2em] text-white">WEBSTORE INVENTORY</h1>
          <p className="mt-1 font-mono text-[10px] uppercase tracking-widest text-[#A1A1A1]">
            {products.length} products · {lowStock.length} low stock
          </p>
        </div>
        <Link
          href="/admin/webstore/analytics"
          className="inline-flex items-center gap-2 rounded-sm border border-[#F5A623]/40 px-4 py-2 font-mono text-xs text-[#F5A623] hover:bg-[#F5A623] hover:text-black"
        >
          <ChartBarIcon className="h-4 w-4" /> Analytics
        </Link>
      </div>

      {error && (
        <div className="rounded-sm border border-red-500/40 bg-red-500/10 p-3 font-mono text-xs text-red-400">
          {error}
        </div>
      )}

      <form onSubmit={handleSubmit} className="grid grid-cols-1 gap-3 rounded-sm border border-white/10 bg-[#111111] p-5 md:grid-cols-3">
        {(
          [
            ["name", "Product Name", "text"],
            ["category", "Category", "text"],
            ["price", "Price (LKR)", "number"],
            ["stock", "Stock Quantity", "number"],
            ["imageUrl", "Image URL (optional)", "text"],
            ["description", "Description", "text"],
          ] as const
        ).map(([field, placeholder, type]) => (
          <input
            key={field}
            type={type}
            required={field !== "imageUrl"}
            placeholder={placeholder}
            value={form[field]}
            onChange={(e) => setForm({ ...form, [field]: e.target.value })}
            className="rounded-sm border border-white/10 bg-black px-3 py-2 font-mono text-xs text-white focus:border-[#F5A623] focus:outline-none"
          />
        ))}
        <div className="flex gap-2 md:col-span-3">
          <button type="submit" className="rounded-sm bg-[#F5A623] px-5 py-2 font-mono text-xs uppercase text-black">
            {editingId ? "Update Product" : "Add Product"}
          </button>
          {editingId && (
            <button
              type="button"
              onClick={() => {
                setEditingId(null);
                setForm(EMPTY_FORM);
              }}
              className="px-4 py-2 font-mono text-xs text-[#A1A1A1]"
            >
              Cancel
            </button>
          )}
        </div>
      </form>

      <input
        placeholder="Filter catalogue..."
        value={search}
        onChange={(e) => setSearch(e.target.value)}
        className="w-full max-w-sm rounded-sm border border-white/10 bg-[#111111] px-3 py-2 font-mono text-xs text-white focus:border-[#F5A623] focus:outline-none"
      />

      {loading ? (
        <div className="h-40 animate-pulse rounded-sm bg-white/5" />
      ) : (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
          {products.map((p) => (
            <div key={p.id} className="flex flex-col justify-between rounded-sm border border-white/10 bg-[#111111] p-5">
              <div>
                <div className="flex items-start justify-between gap-2">
                  <h2 className="font-medium text-white">{p.name}</h2>
                  <span className={`font-mono text-[10px] ${p.stock <= 5 ? "text-red-400" : "text-emerald-400"}`}>
                    Stock: {p.stock}
                  </span>
                </div>
                <p className="mt-1 font-mono text-[10px] uppercase text-[#F5A623]">{p.category}</p>
                <p className="mt-2 text-xs text-[#A1A1A1]">{p.description}</p>
              </div>
              <div className="mt-4 flex items-center justify-between border-t border-white/10 pt-3">
                <span className="font-mono text-sm text-white">{formatLKR(p.price)}</span>
                <div className="flex gap-2">
                  <button
                    type="button"
                    onClick={() => {
                      setEditingId(p.id);
                      setForm({
                        name: p.name,
                        description: p.description,
                        category: p.category,
                        price: String(p.price),
                        stock: String(p.stock),
                        imageUrl: p.imageUrl || "",
                      });
                    }}
                    className="p-1 text-[#A1A1A1] hover:text-white"
                  >
                    <PencilIcon className="h-4 w-4" />
                  </button>
                  <button
                    type="button"
                    onClick={() => handleDelete(p.id)}
                    className="p-1 text-[#A1A1A1] hover:text-red-400"
                  >
                    <TrashIcon className="h-4 w-4" />
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
