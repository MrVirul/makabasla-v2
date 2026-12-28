"use client";

import { useEffect, useState } from "react";
import { useSession } from "next-auth/react";
import { MagnifyingGlassIcon } from "@heroicons/react/24/outline";
import { Modal } from "@/components/ui/Modal";
import { apiFetch, formatPhone, IAM_API, type Customer } from "@/lib/api";

export default function AdminCustomersPage() {
  const { data: session, status } = useSession();
  const [customers, setCustomers] = useState<Customer[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [search, setSearch] = useState("");
  const [selected, setSelected] = useState<Customer | null>(null);

  const token = (session as { accessToken?: string } | null)?.accessToken;

  useEffect(() => {
    if (status === "loading") return;
    if (status === "unauthenticated") {
      setError("Unauthorized access. Session required.");
      setLoading(false);
      return;
    }
    apiFetch<Customer[]>(`${IAM_API}/customers`, { token })
      .then((data) => setCustomers(data || []))
      .catch((err) => setError(err instanceof Error ? err.message : "Failed to load customers"))
      .finally(() => setLoading(false));
  }, [status, token]);

  const q = search.toLowerCase();
  const filtered = customers.filter(
    (c) =>
      c.name.toLowerCase().includes(q) ||
      c.email.toLowerCase().includes(q) ||
      (c.phone || "").includes(search),
  );

  return (
    <div className="mx-auto min-h-screen max-w-[1240px] bg-[#0B0B0B] p-10 text-[#D1D0C5]">
      <div className="mb-10 flex flex-col justify-between gap-6 border-b border-[#1A1A1A] pb-8 md:flex-row md:items-end">
        <div>
          <h1 className="text-3xl font-medium text-white/90">Customer Directory</h1>
          <p className="mt-2 font-mono text-[10px] uppercase tracking-widest text-[#A1A1A1]">
            View registered customers and their vehicles
          </p>
        </div>
        <div className="relative w-full md:w-80">
          <MagnifyingGlassIcon className="absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#A1A1A1]" />
          <input
            placeholder="Search by name, email, or phone..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="w-full rounded-sm border border-white/10 bg-[#1A1A1A]/30 py-2.5 pl-10 pr-4 font-mono text-xs text-white focus:border-[#F5A623] focus:outline-none"
          />
        </div>
      </div>

      {error && (
        <div className="mb-6 rounded-sm border border-rose-400/20 bg-rose-400/5 px-4 py-3 font-mono text-xs text-rose-400">
          {error}
        </div>
      )}

      {loading ? (
        <div className="space-y-3">
          {[1, 2, 3, 4].map((i) => (
            <div key={i} className="h-16 animate-pulse rounded-sm bg-[#1A1A1A]/40" />
          ))}
        </div>
      ) : (
        <div className="overflow-x-auto rounded-sm border border-white/10 bg-[#111111]">
          <table className="w-full text-left font-mono text-xs">
            <thead className="border-b border-white/10 text-[10px] uppercase tracking-widest text-[#A1A1A1]">
              <tr>
                <th className="px-6 py-4">Name</th>
                <th className="px-6 py-4">Email</th>
                <th className="px-6 py-4">Phone</th>
                <th className="px-6 py-4 text-right">Details</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/5">
              {filtered.map((c) => (
                <tr key={c.id} className="hover:bg-white/[0.02]">
                  <td className="px-6 py-4 text-white">{c.name}</td>
                  <td className="px-6 py-4 text-[#A1A1A1]">{c.email}</td>
                  <td className="px-6 py-4">{formatPhone(c.phone)}</td>
                  <td className="px-6 py-4 text-right">
                    <button
                      type="button"
                      onClick={() => setSelected(c)}
                      className="text-[#F5A623] hover:underline"
                    >
                      Inspect
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <Modal
        open={selected !== null}
        onClose={() => setSelected(null)}
        title={selected?.name || "Customer"}
        description={selected?.email}
      >
        {selected && (
          <div className="space-y-4 font-mono text-xs">
            <p>
              <span className="text-[#A1A1A1]">Phone:</span> {formatPhone(selected.phone)}
            </p>
            <div>
              <p className="mb-2 text-[10px] uppercase text-[#A1A1A1]">Vehicles</p>
              {(selected.vehicles || []).length === 0 ? (
                <p className="text-[#A1A1A1]">No registered vehicles.</p>
              ) : (
                <div className="space-y-2">
                  {(selected.vehicles || []).map((v) => (
                    <div key={v.id} className="flex justify-between rounded-sm bg-black/50 px-3 py-2">
                      <span>{v.make} {v.model}</span>
                      <span className="text-[#F5A623]">{v.plate_number}</span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
