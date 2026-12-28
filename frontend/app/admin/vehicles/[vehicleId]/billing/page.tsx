"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { ChevronLeftIcon, PlusIcon, TrashIcon } from "@heroicons/react/24/outline";
import { Modal } from "@/components/ui/Modal";
import { apiFetch, BILLING_API, formatLKR, type BillingData } from "@/lib/api";

export default function VehicleBillingPage() {
  const { vehicleId } = useParams<{ vehicleId: string }>();
  const router = useRouter();
  const [billing, setBilling] = useState<BillingData | null>(null);
  const [loading, setLoading] = useState(true);
  const [modalType, setModalType] = useState<"expense" | "advance" | null>(null);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [busy, setBusy] = useState(false);
  const [form, setForm] = useState({
    date: new Date().toISOString().split("T")[0],
    description: "",
    amount: "",
  });

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setBilling(await apiFetch<BillingData>(`${BILLING_API}/${vehicleId}`));
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  }, [vehicleId]);

  useEffect(() => {
    load();
  }, [load]);

  const submitEntry = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!modalType) return;
    const amount = Number.parseFloat(form.amount);
    if (Number.isNaN(amount)) return;

    setBusy(true);
    try {
      const updated = await apiFetch<BillingData>(`${BILLING_API}/${vehicleId}/${modalType}`, {
        method: "POST",
        body: JSON.stringify({
          date: form.date,
          description: form.description || `Manual ${modalType}`,
          amount,
        }),
      });
      setBilling(updated);
      setModalType(null);
      setForm({ date: new Date().toISOString().split("T")[0], description: "", amount: "" });
    } catch (err) {
      alert(err instanceof Error ? err.message : "Failed to save entry");
    } finally {
      setBusy(false);
    }
  };

  const deleteBilling = async () => {
    setBusy(true);
    try {
      await apiFetch(`${BILLING_API}/${vehicleId}`, { method: "DELETE" });
      router.push("/admin/vehicles");
    } catch (err) {
      alert(err instanceof Error ? err.message : "Delete failed");
    } finally {
      setBusy(false);
    }
  };

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[#0B0B0B]">
        <div className="h-6 w-6 animate-spin rounded-full border-2 border-white/10 border-t-[#F5A623]" />
      </div>
    );
  }

  return (
    <div className="mx-auto min-h-screen max-w-5xl space-y-8 bg-[#0B0B0B] p-10 text-[#D1D0C5]">
      <div className="flex flex-wrap items-center justify-between gap-4 border-b border-white/10 pb-6">
        <div>
          <Link href="/admin/vehicles" className="mb-3 inline-flex items-center gap-1 font-mono text-xs text-[#A1A1A1] hover:text-white">
            <ChevronLeftIcon className="h-4 w-4" /> Back to Vehicles
          </Link>
          <h1 className="text-3xl font-medium text-white">Billing Ledger · Vehicle #{vehicleId}</h1>
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            onClick={() => setModalType("expense")}
            className="flex items-center gap-1.5 rounded-sm border border-[#F5A623]/40 bg-[#F5A623]/10 px-3 py-2 font-mono text-xs text-[#F5A623] hover:bg-[#F5A623] hover:text-black"
          >
            <PlusIcon className="h-4 w-4" /> Expense
          </button>
          <button
            type="button"
            onClick={() => setModalType("advance")}
            className="flex items-center gap-1.5 rounded-sm border border-emerald-500/40 bg-emerald-500/10 px-3 py-2 font-mono text-xs text-emerald-400 hover:bg-emerald-500 hover:text-black"
          >
            <PlusIcon className="h-4 w-4" /> Advance
          </button>
          <Link
            href={`/admin/vehicles/${vehicleId}/billing/invoice`}
            className="rounded-sm border border-white/20 px-3 py-2 font-mono text-xs text-white hover:border-white"
          >
            Printable Invoice
          </Link>
          <button
            type="button"
            onClick={() => setConfirmDelete(true)}
            className="rounded-sm border border-red-500/40 px-3 py-2 font-mono text-xs text-red-400 hover:bg-red-500/20"
          >
            <TrashIcon className="h-4 w-4" />
          </button>
        </div>
      </div>

      {billing ? (
        <>
          <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
            <div className="rounded-sm border border-white/10 bg-[#111111] p-5">
              <p className="font-mono text-[10px] uppercase text-[#A1A1A1]">Total Expenses</p>
              <p className="mt-2 font-mono text-2xl text-white">{formatLKR(billing.total_expenses)}</p>
            </div>
            <div className="rounded-sm border border-white/10 bg-[#111111] p-5">
              <p className="font-mono text-[10px] uppercase text-[#A1A1A1]">Total Advances</p>
              <p className="mt-2 font-mono text-2xl text-emerald-400">{formatLKR(billing.total_advances)}</p>
            </div>
            <div className="rounded-sm border border-white/10 bg-[#111111] p-5">
              <p className="font-mono text-[10px] uppercase text-[#A1A1A1]">Balance Due</p>
              <p className="mt-2 font-mono text-2xl text-[#F5A623]">{formatLKR(billing.balance_due)}</p>
            </div>
          </div>

          <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
            {(
              [
                ["Expenses", billing.expenses || [], "text-white"],
                ["Advances", billing.advances || [], "text-emerald-400"],
              ] as const
            ).map(([label, list, color]) => (
              <div key={label} className="rounded-sm border border-white/10 bg-[#111111] p-5">
                <h2 className="mb-4 font-mono text-xs uppercase tracking-widest text-[#A1A1A1]">
                  {label} ({list.length})
                </h2>
                <div className="divide-y divide-white/5 font-mono text-xs">
                  {list.map((item) => (
                    <div key={item.id} className="flex items-center justify-between py-2.5">
                      <div>
                        <p className="text-white">{item.description}</p>
                        <p className="text-[10px] text-[#A1A1A1]">{item.date}</p>
                      </div>
                      <span className={color}>{formatLKR(item.amount)}</span>
                    </div>
                  ))}
                  {list.length === 0 && (
                    <p className="py-4 text-[#A1A1A1]">No {label.toLowerCase()} recorded.</p>
                  )}
                </div>
              </div>
            ))}
          </div>
        </>
      ) : (
        <div className="rounded-sm border border-white/10 bg-[#111111] p-8 font-mono text-xs text-[#A1A1A1]">
          Billing record not found for vehicle #{vehicleId}.
        </div>
      )}

      <Modal
        open={modalType !== null}
        onClose={() => setModalType(null)}
        title={`Add ${modalType === "advance" ? "Advance Payment" : "Expense"}`}
      >
        <form onSubmit={submitEntry} className="space-y-3">
          <input
            type="date"
            required
            value={form.date}
            onChange={(e) => setForm({ ...form, date: e.target.value })}
            className="w-full rounded-sm border border-white/10 bg-black px-3 py-2 font-mono text-xs text-white"
          />
          <input
            type="text"
            required
            placeholder="Description"
            value={form.description}
            onChange={(e) => setForm({ ...form, description: e.target.value })}
            className="w-full rounded-sm border border-white/10 bg-black px-3 py-2 font-mono text-xs text-white"
          />
          <input
            type="number"
            step="0.01"
            required
            placeholder="Amount (LKR)"
            value={form.amount}
            onChange={(e) => setForm({ ...form, amount: e.target.value })}
            className="w-full rounded-sm border border-white/10 bg-black px-3 py-2 font-mono text-xs text-white"
          />
          <div className="flex justify-end gap-3 pt-2">
            <button type="button" onClick={() => setModalType(null)} className="px-3 py-2 font-mono text-xs text-[#A1A1A1]">
              Cancel
            </button>
            <button type="submit" disabled={busy} className="rounded-sm bg-[#F5A623] px-4 py-2 font-mono text-xs uppercase text-black">
              {busy ? "Saving..." : "Submit"}
            </button>
          </div>
        </form>
      </Modal>

      <Modal
        open={confirmDelete}
        onClose={() => setConfirmDelete(false)}
        title="Delete Billing Record"
        description="This permanently removes all expenses and advances for this vehicle."
      >
        <div className="flex justify-end gap-3">
          <button type="button" onClick={() => setConfirmDelete(false)} className="px-3 py-2 font-mono text-xs text-[#A1A1A1]">
            Cancel
          </button>
          <button type="button" disabled={busy} onClick={deleteBilling} className="rounded-sm bg-red-600 px-4 py-2 font-mono text-xs uppercase text-white">
            Delete
          </button>
        </div>
      </Modal>
    </div>
  );
}
