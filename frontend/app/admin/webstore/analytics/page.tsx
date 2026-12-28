"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ArrowLeftIcon } from "@heroicons/react/24/outline";
import { apiFetch, formatLKR, WEBSTORE_API } from "@/lib/api";

interface AnalyticsData {
  totalRevenue: number;
  totalItemsSold: number;
  lowStockItems: number;
  activeProducts: number;
}

export default function AnalyticsDashboard() {
  const [data, setData] = useState<AnalyticsData | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    apiFetch<AnalyticsData>(`${WEBSTORE_API}/analytics`)
      .then(setData)
      .catch((err) => setError(err instanceof Error ? err.message : "Failed to load analytics"));
  }, []);

  const cards = data
    ? [
        { label: "Total Revenue", value: formatLKR(data.totalRevenue) },
        { label: "Items Sold", value: String(data.totalItemsSold) },
        { label: "Active Products", value: String(data.activeProducts) },
        { label: "Low Stock Alerts", value: String(data.lowStockItems), danger: data.lowStockItems > 0 },
      ]
    : [];

  return (
    <div className="mx-auto max-w-6xl space-y-8 p-8 text-[#D1D0C5]">
      <Link href="/admin/webstore" className="inline-flex items-center gap-2 font-mono text-xs text-white/60 hover:text-white">
        <ArrowLeftIcon className="h-4 w-4" /> Back to Webstore
      </Link>
      <h1 className="text-2xl font-light tracking-[0.2em] text-white">WEBSTORE ANALYTICS</h1>

      {error && (
        <div className="rounded-sm border border-red-500/40 bg-red-500/10 p-3 font-mono text-xs text-red-400">
          {error}
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-4">
        {cards.map((c) => (
          <div key={c.label} className="rounded-sm border border-white/10 bg-[#121212] p-6">
            <p className="font-mono text-[10px] uppercase tracking-widest text-[#A1A1A1]">{c.label}</p>
            <p className={`mt-3 font-mono text-2xl ${c.danger ? "text-red-400" : "text-white"}`}>{c.value}</p>
          </div>
        ))}
      </div>
    </div>
  );
}
