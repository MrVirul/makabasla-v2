"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { ArrowLeftIcon, MagnifyingGlassIcon } from "@heroicons/react/24/outline";
import { apiFetch, formatLKR, WEBSTORE_API, type Product } from "@/lib/api";

const WHATSAPP_NUMBER = "94772215243";

export default function PublicWebstore() {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [search, setSearch] = useState("");

  const load = useCallback(async (q = "") => {
    try {
      const url = q
        ? `${WEBSTORE_API}/products?search=${encodeURIComponent(q)}`
        : `${WEBSTORE_API}/products`;
      setProducts((await apiFetch<Product[]>(url)) || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load catalogue");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    const t = setTimeout(() => load(search), 250);
    return () => clearTimeout(t);
  }, [search, load]);

  const inquire = (msg: string) =>
    window.open(`https://wa.me/${WHATSAPP_NUMBER}?text=${encodeURIComponent(msg)}`, "_blank");

  return (
    <div className="min-h-screen bg-[#0B0B0B] p-8 text-white">
      <div className="mx-auto max-w-7xl space-y-10">
        <Link href="/" className="inline-flex items-center gap-2 font-mono text-[10px] uppercase tracking-[0.2em] text-white/70 hover:text-white">
          <ArrowLeftIcon className="h-4 w-4" /> Back to Home
        </Link>

        <div className="flex flex-wrap items-end justify-between gap-6 border-b border-[#1A1A1A] pb-6">
          <div>
            <h1 className="text-4xl font-light tracking-[0.2em]">WEBSTORE</h1>
            <div className="mt-3 h-px w-16 bg-[#F5A623]" />
          </div>

          <div className="flex flex-wrap items-center gap-4">
            <div className="relative">
              <MagnifyingGlassIcon className="absolute left-0 top-1/2 h-4 w-4 -translate-y-1/2 text-white/50" />
              <input
                placeholder="SEARCH CATALOGUE..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="h-10 w-64 border-b border-white/20 bg-transparent pl-7 font-mono text-xs text-white focus:border-[#F5A623] focus:outline-none"
              />
            </div>
            <button
              type="button"
              onClick={() => inquire("Hello, I have a general inquiry about your products and services.")}
              className="h-10 border border-white/15 bg-[#1A1A1A] px-5 font-mono text-[10px] uppercase tracking-widest text-[#D1D0C5] hover:border-[#F5A623]"
            >
              Contact via WhatsApp
            </button>
          </div>
        </div>

        {error && (
          <div className="rounded-sm border border-red-500/40 bg-red-500/10 p-3 font-mono text-xs text-red-400">
            {error}
          </div>
        )}

        {loading ? (
          <div className="flex h-48 items-center justify-center">
            <div className="h-6 w-6 animate-spin rounded-full border-2 border-white/10 border-t-[#F5A623]" />
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
            {products.map((p) => (
              <div key={p.id} className="flex flex-col justify-between rounded-sm border border-white/10 bg-[#121212] p-6">
                <div>
                  {p.imageUrl && (
                    <img src={p.imageUrl} alt={p.name} className="mb-4 h-44 w-full rounded-sm object-cover" />
                  )}
                  <span className="font-mono text-[10px] uppercase tracking-widest text-[#F5A623]">
                    {p.category}
                  </span>
                  <h2 className="mt-1 text-lg font-medium">{p.name}</h2>
                  <p className="mt-2 text-xs text-[#A1A1A1]">{p.description}</p>
                </div>
                <div className="mt-6 flex items-center justify-between border-t border-white/10 pt-4">
                  <span className="font-mono text-sm">{formatLKR(p.price)}</span>
                  <button
                    type="button"
                    disabled={p.stock <= 0}
                    onClick={() => inquire(`Hello, I would like to inquire about the spare part: ${p.name}`)}
                    className="rounded-sm border border-[#F5A623]/40 px-4 py-1.5 font-mono text-[10px] uppercase tracking-widest text-[#F5A623] hover:bg-[#F5A623] hover:text-black disabled:opacity-40"
                  >
                    {p.stock > 0 ? "Inquire" : "Out of Stock"}
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
