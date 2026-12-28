"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useSession } from "next-auth/react";
import { RefreshCcw } from "lucide-react";
import {
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import {
  apiFetch,
  formatLKR,
  GATEWAY_URL,
  type DashboardOverview,
} from "@/lib/api";

type TimeRange = "weekly" | "monthly" | "yearly";

export default function AdminDashboard() {
  const { data: session, status } = useSession();
  const [range, setRange] = useState<TimeRange>("monthly");
  const [data, setData] = useState<DashboardOverview | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const token = (session as { accessToken?: string } | null)?.accessToken;

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const overview = await apiFetch<DashboardOverview>(
        `${GATEWAY_URL}/api/dashboard/overview?range=${range}`,
        { token },
      );
      setData(overview);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load dashboard");
    } finally {
      setLoading(false);
    }
  }, [range, token]);

  useEffect(() => {
    if (status !== "loading") load();
  }, [status, load]);

  if (loading && !data) {
    return (
      <div className="min-h-screen space-y-6 bg-[#0B0B0B] p-10 animate-pulse">
        <div className="h-9 w-64 rounded bg-white/5" />
        <div className="grid grid-cols-1 gap-4 md:grid-cols-4">
          {[1, 2, 3, 4].map((i) => (
            <div key={i} className="h-28 rounded border border-white/5 bg-white/5" />
          ))}
        </div>
      </div>
    );
  }

  const stats = data?.stats;
  const kpis = [
    { label: "Total Billed", value: formatLKR(stats?.revenue ?? 0), accent: "text-white" },
    { label: "Advances Collected", value: formatLKR(stats?.advances ?? 0), accent: "text-emerald-400" },
    { label: "Balance Due", value: formatLKR(stats?.balance ?? 0), accent: "text-[#F5A623]" },
    {
      label: "Active Fleet / Cycles",
      value: `${stats?.total_vehicles ?? 0} / ${stats?.active_cycles ?? 0}`,
      accent: "text-white",
    },
  ];

  return (
    <div className="mx-auto min-h-screen max-w-[1400px] space-y-10 bg-[#0B0B0B] p-10 text-[#D1D0C5]">
      <div className="flex flex-col justify-between gap-4 border-b border-white/5 pb-8 md:flex-row md:items-center">
        <div>
          <h1 className="text-3xl font-medium tracking-tight text-white/90">
            Dashboard Overview
          </h1>
          <p className="mt-2 font-mono text-[10px] uppercase tracking-widest text-[#A1A1A1]">
            Aggregated by Go API Gateway · Collection rate {(stats?.collection_rate ?? 0).toFixed(1)}%
          </p>
        </div>

        <div className="flex items-center gap-2">
          {(["weekly", "monthly", "yearly"] as const).map((r) => (
            <button
              key={r}
              type="button"
              onClick={() => setRange(r)}
              className={`rounded-sm border px-3 py-2 font-mono text-[10px] uppercase tracking-widest transition-colors ${
                range === r
                  ? "border-[#F5A623] bg-[#F5A623]/15 text-[#F5A623]"
                  : "border-white/10 bg-white/[0.02] text-[#A1A1A1] hover:text-white"
              }`}
            >
              {r}
            </button>
          ))}
          <button
            type="button"
            onClick={load}
            aria-label="Refresh dashboard"
            className="rounded-sm border border-white/10 bg-white/[0.02] p-2 text-[#A1A1A1] hover:text-[#F5A623]"
          >
            <RefreshCcw className="h-4 w-4" />
          </button>
        </div>
      </div>

      {error && (
        <div className="rounded-sm border border-red-900/50 bg-red-900/20 p-4 font-mono text-xs text-red-400">
          SYSTEM_ERROR: {error}
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-4">
        {kpis.map((k) => (
          <div key={k.label} className="rounded-sm border border-white/10 bg-[#111111] p-5">
            <p className="font-mono text-[10px] uppercase tracking-widest text-[#A1A1A1]">{k.label}</p>
            <p className={`mt-3 font-mono text-2xl font-medium ${k.accent}`}>{k.value}</p>
          </div>
        ))}
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div className="rounded-sm border border-white/10 bg-[#111111] p-6 lg:col-span-2">
          <h2 className="mb-4 font-mono text-xs uppercase tracking-widest text-white/80">
            Cashflow ({range})
          </h2>
          <div className="h-72">
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={data?.series ?? []}>
                <CartesianGrid stroke="#1f1f1f" strokeDasharray="3 3" />
                <XAxis dataKey="name" stroke="#888" fontSize={11} />
                <YAxis stroke="#888" fontSize={11} />
                <Tooltip
                  contentStyle={{ background: "#111", border: "1px solid #333", fontSize: 12 }}
                />
                <Legend />
                <Line type="monotone" dataKey="income" name="Advances" stroke="#10B981" strokeWidth={2} dot={false} />
                <Line type="monotone" dataKey="expenses" name="Expenses" stroke="#F5A623" strokeWidth={2} dot={false} />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </div>

        <div className="rounded-sm border border-white/10 bg-[#111111] p-6">
          <h2 className="mb-4 font-mono text-xs uppercase tracking-widest text-white/80">
            Fleet by Make
          </h2>
          <div className="h-72">
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={data?.distribution ?? []}
                  dataKey="value"
                  nameKey="name"
                  innerRadius={45}
                  outerRadius={80}
                />
                <Tooltip contentStyle={{ background: "#111", border: "1px solid #333", fontSize: 12 }} />
                <Legend />
              </PieChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>

      <div className="rounded-sm border border-white/10 bg-[#111111] p-6">
        <div className="mb-4 flex items-center justify-between">
          <h2 className="font-mono text-xs uppercase tracking-widest text-white/80">
            Active Billing Cycles
          </h2>
          <Link href="/admin/vehicles" className="font-mono text-[10px] uppercase tracking-widest text-[#F5A623] hover:underline">
            View Fleet →
          </Link>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left font-mono text-xs">
            <thead className="border-b border-white/10 text-[10px] uppercase tracking-widest text-[#A1A1A1]">
              <tr>
                <th className="py-3">Vehicle ID</th>
                <th className="py-3">Expenses</th>
                <th className="py-3">Advances</th>
                <th className="py-3">Balance Due</th>
                <th className="py-3 text-right">Ledger</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/5">
              {(data?.billings ?? []).map((b) => (
                <tr key={b.id} className="hover:bg-white/[0.02]">
                  <td className="py-3 text-white">#{b.vehicle_id}</td>
                  <td className="py-3">{formatLKR(b.total_expenses)}</td>
                  <td className="py-3 text-emerald-400">{formatLKR(b.total_advances)}</td>
                  <td className="py-3 text-[#F5A623]">{formatLKR(b.balance_due)}</td>
                  <td className="py-3 text-right">
                    <Link
                      href={`/admin/vehicles/${b.vehicle_id}/billing`}
                      className="text-[#F5A623] hover:underline"
                    >
                      Open →
                    </Link>
                  </td>
                </tr>
              ))}
              {(!data?.billings || data.billings.length === 0) && (
                <tr>
                  <td colSpan={5} className="py-6 text-center text-[#A1A1A1]">
                    No active billing records found.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
