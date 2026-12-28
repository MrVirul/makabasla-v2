"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useSession } from "next-auth/react";
import {
  BanknotesIcon,
  ClipboardDocumentListIcon,
  MagnifyingGlassIcon,
  PlusIcon,
} from "@heroicons/react/24/outline";
import { Modal } from "@/components/ui/Modal";
import {
  apiFetch,
  BILLING_API,
  GATEWAY_URL,
  type DashboardOverview,
  type Vehicle,
} from "@/lib/api";

export default function AdminVehiclesPage() {
  const { data: session, status } = useSession();
  const router = useRouter();
  const [vehicles, setVehicles] = useState<Vehicle[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [search, setSearch] = useState("");
  const [confirmVehicle, setConfirmVehicle] = useState<Vehicle | null>(null);
  const [starting, setStarting] = useState(false);

  const token = (session as { accessToken?: string } | null)?.accessToken;

  useEffect(() => {
    if (status === "loading") return;
    if (status === "unauthenticated") {
      setError("Unauthorized access. Session required.");
      setLoading(false);
      return;
    }
    apiFetch<DashboardOverview>(`${GATEWAY_URL}/api/dashboard/overview`, { token })
      .then((res) => setVehicles(res.vehicles || []))
      .catch((err) => setError(err instanceof Error ? err.message : "Failed to load vehicles"))
      .finally(() => setLoading(false));
  }, [status, token]);

  const startBilling = async (vehicleId: number) => {
    setStarting(true);
    try {
      await apiFetch(`${BILLING_API}/${vehicleId}`, { method: "POST", token });
      router.push(`/admin/vehicles/${vehicleId}/billing`);
    } catch (err) {
      alert(err instanceof Error ? err.message : "Failed to start billing");
    } finally {
      setStarting(false);
      setConfirmVehicle(null);
    }
  };

  const q = search.toLowerCase();
  const filtered = vehicles.filter(
    (v) =>
      v.plate_number.toLowerCase().includes(q) ||
      v.make.toLowerCase().includes(q) ||
      v.model.toLowerCase().includes(q) ||
      (v.customer?.name || "").toLowerCase().includes(q),
  );

  return (
    <div className="mx-auto min-h-screen max-w-[1240px] bg-[#0B0B0B] p-10 text-[#D1D0C5]">
      <div className="mb-10 flex flex-col justify-between gap-6 border-b border-white/10 pb-8 md:flex-row md:items-end">
        <div>
          <h1 className="text-3xl font-medium text-white/90">Vehicle Hub</h1>
          <p className="mt-2 text-sm text-[#A1A1A1]">Manage registered vehicles, tasks, and billing cycles</p>
        </div>
        <div className="relative w-full md:w-80">
          <MagnifyingGlassIcon className="absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#A1A1A1]" />
          <input
            placeholder="Search plate, make, model, owner..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="w-full rounded-sm border border-white/10 bg-white/[0.03] py-2.5 pl-10 pr-4 font-mono text-xs text-white focus:border-[#F5A623] focus:outline-none"
          />
        </div>
      </div>

      {error && (
        <div className="mb-6 rounded-sm border border-red-500/30 bg-red-500/10 p-4 font-mono text-xs text-red-400">
          {error}
        </div>
      )}

      {loading ? (
        <div className="space-y-3">
          {[1, 2, 3, 4].map((i) => (
            <div key={i} className="h-20 animate-pulse rounded-sm bg-white/5" />
          ))}
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
          {filtered.map((v) => (
            <div key={v.id} className="flex flex-col justify-between gap-4 rounded-sm border border-white/10 bg-[#111111] p-5">
              <div className="flex items-start justify-between">
                <div>
                  <span className="font-mono text-xs uppercase tracking-widest text-[#F5A623]">
                    {v.plate_number}
                  </span>
                  <h2 className="mt-1 text-lg font-medium text-white">
                    {v.year} {v.make} {v.model}
                  </h2>
                  <p className="mt-1 font-mono text-xs text-[#A1A1A1]">
                    {v.color} {v.customer ? `· ${v.customer.name} (${v.customer.phone || v.customer.email})` : ""}
                  </p>
                </div>
                <span className="font-mono text-[10px] text-[#A1A1A1]">#{v.id}</span>
              </div>

              <div className="flex flex-wrap gap-2 border-t border-white/10 pt-3">
                <Link
                  href={`/admin/vehicles/${v.id}/tasks`}
                  className="inline-flex items-center gap-1.5 rounded-sm border border-white/15 px-3 py-1.5 font-mono text-xs text-white/80 hover:border-white hover:text-white"
                >
                  <ClipboardDocumentListIcon className="h-4 w-4" /> Tasks
                </Link>
                {v.has_billing ? (
                  <Link
                    href={`/admin/vehicles/${v.id}/billing`}
                    className="inline-flex items-center gap-1.5 rounded-sm border border-[#F5A623]/40 bg-[#F5A623]/10 px-3 py-1.5 font-mono text-xs text-[#F5A623] hover:bg-[#F5A623] hover:text-black"
                  >
                    <BanknotesIcon className="h-4 w-4" /> Open Billing
                  </Link>
                ) : (
                  <button
                    type="button"
                    onClick={() => setConfirmVehicle(v)}
                    className="inline-flex items-center gap-1.5 rounded-sm border border-emerald-500/40 px-3 py-1.5 font-mono text-xs text-emerald-400 hover:bg-emerald-500/20"
                  >
                    <PlusIcon className="h-4 w-4" /> Start Billing
                  </button>
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      <Modal
        open={confirmVehicle !== null}
        onClose={() => setConfirmVehicle(null)}
        title="Initialize Billing Cycle"
        description={`Start a new billing ledger for ${confirmVehicle?.plate_number}?`}
      >
        <div className="flex justify-end gap-3">
          <button type="button" onClick={() => setConfirmVehicle(null)} className="px-3 py-2 font-mono text-xs text-[#A1A1A1]">
            Cancel
          </button>
          <button
            type="button"
            disabled={starting}
            onClick={() => confirmVehicle && startBilling(confirmVehicle.id)}
            className="rounded-sm bg-[#F5A623] px-4 py-2 font-mono text-xs uppercase text-black"
          >
            {starting ? "Starting..." : "Confirm"}
          </button>
        </div>
      </Modal>
    </div>
  );
}
