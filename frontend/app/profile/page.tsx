"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Image from "next/image";
import { useSession } from "next-auth/react";
import { PencilIcon, PlusIcon, TrashIcon } from "@heroicons/react/24/outline";
import NavBar from "@/components/NavBar";
import { Modal } from "@/components/ui/Modal";
import {
  apiFetch,
  formatLKR,
  GATEWAY_URL,
  IAM_API,
  type BillingData,
  type Customer,
  type ProfileSummary,
  type Vehicle,
} from "@/lib/api";

const EMPTY_VEHICLE = {
  make: "",
  model: "",
  year: new Date().getFullYear(),
  color: "",
  plate_number: "",
  image_url: "",
};

export default function ProfilePage() {
  const { data: session, status } = useSession();
  const [profile, setProfile] = useState<(Customer & { vehicles: Vehicle[] }) | null>(null);
  const [billings, setBillings] = useState<Record<number, BillingData>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const [editingPhone, setEditingPhone] = useState(false);
  const [phoneInput, setPhoneInput] = useState("");
  const [saving, setSaving] = useState(false);

  const [vehicleModal, setVehicleModal] = useState<"add" | "edit" | null>(null);
  const [editingVehicleId, setEditingVehicleId] = useState<number | null>(null);
  const [vehicleForm, setVehicleForm] = useState(EMPTY_VEHICLE);
  const [deleteTarget, setDeleteTarget] = useState<Vehicle | null>(null);
  const [billingVehicleId, setBillingVehicleId] = useState<number | null>(null);

  const syncedRef = useRef(false);
  const userId = session?.user?.id || (session?.user as { sub?: string } | undefined)?.sub;
  const token = (session as { accessToken?: string } | null)?.accessToken;

  const loadSummary = useCallback(async () => {
    if (!userId) return;
    setLoading(true);
    setError(null);
    try {
      const summary = await apiFetch<ProfileSummary>(
        `${GATEWAY_URL}/api/profile/${encodeURIComponent(userId)}/summary`,
        { token },
      );
      setProfile({ ...summary.profile, vehicles: summary.profile.vehicles || [] });
      setPhoneInput(summary.profile.phone || "");
      setBillings(summary.billings || {});
    } catch {
      if (!syncedRef.current && session?.user) {
        syncedRef.current = true;
        try {
          await apiFetch(`${IAM_API}/profile`, {
            method: "POST",
            token,
            body: JSON.stringify({
              id: userId,
              email: session.user.email || "",
              name: session.user.name || "",
              phone: "",
              role: "CUSTOMER",
              image: session.user.image || "",
            }),
          });
          const retry = await apiFetch<ProfileSummary>(
            `${GATEWAY_URL}/api/profile/${encodeURIComponent(userId)}/summary`,
            { token },
          );
          setProfile({ ...retry.profile, vehicles: retry.profile.vehicles || [] });
          setPhoneInput(retry.profile.phone || "");
          setBillings(retry.billings || {});
        } catch (err) {
          setError(err instanceof Error ? err.message : "Failed to load profile");
        }
      } else {
        setError("Failed to load profile summary.");
      }
    } finally {
      setLoading(false);
    }
  }, [userId, token, session]);

  useEffect(() => {
    if (status === "authenticated" && userId) loadSummary();
    else if (status === "unauthenticated") setLoading(false);
  }, [status, userId, loadSummary]);

  const savePhone = async () => {
    if (!profile) return;
    setSaving(true);
    try {
      await apiFetch(`${IAM_API}/profile`, {
        method: "POST",
        token,
        body: JSON.stringify({
          id: profile.id,
          email: profile.email,
          name: profile.name,
          phone: phoneInput,
          role: "CUSTOMER",
          image: profile.image_url || "",
        }),
      });
      setProfile({ ...profile, phone: phoneInput });
      setEditingPhone(false);
      setNotice("Phone number updated.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to update phone");
    } finally {
      setSaving(false);
    }
  };

  const openAddVehicle = () => {
    setEditingVehicleId(null);
    setVehicleForm(EMPTY_VEHICLE);
    setVehicleModal("add");
  };

  const openEditVehicle = (v: Vehicle) => {
    setEditingVehicleId(v.id);
    setVehicleForm({
      make: v.make,
      model: v.model,
      year: v.year,
      color: v.color,
      plate_number: v.plate_number,
      image_url: v.image_url || "",
    });
    setVehicleModal("edit");
  };

  const submitVehicle = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!profile) return;
    setSaving(true);
    try {
      const payload = {
        ...(editingVehicleId ? { id: editingVehicleId } : {}),
        customer_id: profile.id,
        ...vehicleForm,
        year: Number(vehicleForm.year),
      };
      await apiFetch(`${IAM_API}/vehicle`, {
        method: vehicleModal === "edit" ? "PUT" : "POST",
        token,
        body: JSON.stringify(payload),
      });
      setVehicleModal(null);
      setNotice(vehicleModal === "edit" ? "Vehicle updated." : "Vehicle added.");
      await loadSummary();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save vehicle");
    } finally {
      setSaving(false);
    }
  };

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    setSaving(true);
    try {
      await apiFetch(`${IAM_API}/vehicle/${deleteTarget.id}`, { method: "DELETE", token });
      setDeleteTarget(null);
      setNotice("Vehicle removed.");
      await loadSummary();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete vehicle");
    } finally {
      setSaving(false);
    }
  };

  const activeBilling = billingVehicleId ? billings[billingVehicleId] : null;

  return (
    <div className="min-h-screen bg-[#0B0B0B] text-[#D1D0C5]">
      <NavBar />
      <main className="mx-auto max-w-5xl px-6 pb-16 pt-28">
        {loading ? (
          <div className="flex h-64 items-center justify-center">
            <div className="h-6 w-6 animate-spin rounded-full border-2 border-white/10 border-t-[#F5A623]" />
          </div>
        ) : !profile ? (
          <div className="rounded-sm border border-white/10 bg-[#111111] p-8 text-center font-mono text-xs text-[#A1A1A1]">
            {error || "Please sign in to view your customer profile."}
          </div>
        ) : (
          <div className="space-y-8">
            {error && (
              <div className="rounded-sm border border-red-500/40 bg-red-500/10 px-4 py-3 font-mono text-xs text-red-400">
                {error}
              </div>
            )}
            {notice && (
              <div className="rounded-sm border border-emerald-500/40 bg-emerald-500/10 px-4 py-3 font-mono text-xs text-emerald-400">
                {notice}
              </div>
            )}

            <section className="flex flex-col items-start justify-between gap-6 rounded-sm border border-white/10 bg-[#111111] p-6 sm:flex-row sm:items-center">
              <div className="flex items-center gap-5">
                <div className="relative flex h-16 w-16 items-center justify-center overflow-hidden rounded-full border border-[#F5A623]/40 bg-[#1A1A1A] font-mono text-xl text-[#F5A623]">
                  {profile.image_url ? (
                    <Image src={profile.image_url} alt={profile.name} fill className="object-cover" />
                  ) : (
                    profile.name?.charAt(0) || "U"
                  )}
                </div>
                <div>
                  <h1 className="text-2xl font-medium text-white">{profile.name}</h1>
                  <p className="font-mono text-xs text-[#A1A1A1]">{profile.email}</p>
                  <div className="mt-2 flex items-center gap-2 font-mono text-xs">
                    {editingPhone ? (
                      <>
                        <input
                          value={phoneInput}
                          onChange={(e) => setPhoneInput(e.target.value)}
                          placeholder="0771234567"
                          className="rounded-sm border border-white/20 bg-black px-2 py-1 text-white focus:border-[#F5A623] focus:outline-none"
                        />
                        <button
                          type="button"
                          disabled={saving}
                          onClick={savePhone}
                          className="rounded-sm bg-[#F5A623] px-2.5 py-1 text-black"
                        >
                          Save
                        </button>
                        <button
                          type="button"
                          onClick={() => setEditingPhone(false)}
                          className="text-[#A1A1A1] hover:text-white"
                        >
                          Cancel
                        </button>
                      </>
                    ) : (
                      <>
                        <span className="text-white/80">{profile.phone || "No phone set"}</span>
                        <button
                          type="button"
                          onClick={() => setEditingPhone(true)}
                          className="text-[#F5A623] hover:underline"
                        >
                          Edit
                        </button>
                      </>
                    )}
                  </div>
                </div>
              </div>

              <button
                type="button"
                onClick={openAddVehicle}
                className="flex items-center gap-2 rounded-sm border border-[#F5A623]/40 bg-[#F5A623]/10 px-4 py-2 font-mono text-xs uppercase tracking-wider text-[#F5A623] hover:bg-[#F5A623] hover:text-black"
              >
                <PlusIcon className="h-4 w-4" /> Register Vehicle
              </button>
            </section>

            <section className="space-y-4">
              <h2 className="font-mono text-xs uppercase tracking-widest text-[#A1A1A1]">
                Registered Vehicles ({profile.vehicles.length})
              </h2>
              {profile.vehicles.length === 0 ? (
                <div className="rounded-sm border border-dashed border-white/10 p-10 text-center font-mono text-xs text-[#A1A1A1]">
                  No vehicles registered yet.
                </div>
              ) : (
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                  {profile.vehicles.map((v) => {
                    const b = billings[v.id];
                    return (
                      <div key={v.id} className="rounded-sm border border-white/10 bg-[#111111] p-5">
                        <div className="flex items-start justify-between">
                          <div>
                            <h3 className="text-lg font-medium text-white">
                              {v.year} {v.make} {v.model}
                            </h3>
                            <p className="mt-1 font-mono text-xs text-[#F5A623]">{v.plate_number}</p>
                            <p className="font-mono text-[11px] text-[#A1A1A1]">{v.color}</p>
                          </div>
                          <div className="flex gap-2">
                            <button
                              type="button"
                              onClick={() => openEditVehicle(v)}
                              className="p-1.5 text-[#A1A1A1] hover:text-white"
                            >
                              <PencilIcon className="h-4 w-4" />
                            </button>
                            <button
                              type="button"
                              onClick={() => setDeleteTarget(v)}
                              className="p-1.5 text-[#A1A1A1] hover:text-red-400"
                            >
                              <TrashIcon className="h-4 w-4" />
                            </button>
                          </div>
                        </div>

                        <div className="mt-4 flex items-center justify-between border-t border-white/10 pt-3 font-mono text-xs">
                          {b ? (
                            <>
                              <span className="text-[#A1A1A1]">
                                Balance: <strong className="text-[#F5A623]">{formatLKR(b.balance_due)}</strong>
                              </span>
                              <button
                                type="button"
                                onClick={() => setBillingVehicleId(v.id)}
                                className="text-[#F5A623] hover:underline"
                              >
                                View Statement →
                              </button>
                            </>
                          ) : (
                            <span className="text-[#A1A1A1]">No active billing cycle</span>
                          )}
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </section>
          </div>
        )}
      </main>

      <Modal
        open={vehicleModal !== null}
        onClose={() => setVehicleModal(null)}
        title={vehicleModal === "edit" ? "Edit Vehicle" : "Register Vehicle"}
      >
        <form onSubmit={submitVehicle} className="space-y-3">
          {(
            [
              ["make", "Make (e.g. Land Rover)"],
              ["model", "Model (e.g. Defender 110)"],
              ["plate_number", "Plate Number"],
              ["color", "Color"],
              ["image_url", "Image URL (optional)"],
            ] as const
          ).map(([field, label]) => (
            <input
              key={field}
              required={field !== "image_url"}
              placeholder={label}
              value={vehicleForm[field]}
              onChange={(e) => setVehicleForm({ ...vehicleForm, [field]: e.target.value })}
              className="w-full rounded-sm border border-white/10 bg-black px-3 py-2 font-mono text-xs text-white focus:border-[#F5A623] focus:outline-none"
            />
          ))}
          <input
            type="number"
            required
            placeholder="Year"
            value={vehicleForm.year}
            onChange={(e) => setVehicleForm({ ...vehicleForm, year: Number(e.target.value) })}
            className="w-full rounded-sm border border-white/10 bg-black px-3 py-2 font-mono text-xs text-white focus:border-[#F5A623] focus:outline-none"
          />
          <div className="flex justify-end gap-3 pt-2">
            <button type="button" onClick={() => setVehicleModal(null)} className="px-3 py-2 font-mono text-xs text-[#A1A1A1]">
              Cancel
            </button>
            <button
              type="submit"
              disabled={saving}
              className="rounded-sm bg-[#F5A623] px-4 py-2 font-mono text-xs uppercase text-black"
            >
              {saving ? "Saving..." : "Save"}
            </button>
          </div>
        </form>
      </Modal>

      <Modal
        open={deleteTarget !== null}
        onClose={() => setDeleteTarget(null)}
        title="Remove Vehicle"
        description={`Remove ${deleteTarget?.plate_number} from your garage?`}
      >
        <div className="flex justify-end gap-3">
          <button type="button" onClick={() => setDeleteTarget(null)} className="px-3 py-2 font-mono text-xs text-[#A1A1A1]">
            Cancel
          </button>
          <button
            type="button"
            disabled={saving}
            onClick={confirmDelete}
            className="rounded-sm bg-red-600 px-4 py-2 font-mono text-xs uppercase text-white"
          >
            Delete
          </button>
        </div>
      </Modal>

      <Modal
        open={activeBilling !== null}
        onClose={() => setBillingVehicleId(null)}
        title={`Billing Statement · Vehicle #${billingVehicleId ?? ""}`}
        maxWidth="max-w-2xl"
      >
        {activeBilling && (
          <div className="space-y-4 font-mono text-xs">
            <div className="grid grid-cols-3 gap-3 rounded-sm bg-black/50 p-3">
              <div>
                <div className="text-[10px] text-[#A1A1A1]">EXPENSES</div>
                <div className="text-white">{formatLKR(activeBilling.total_expenses)}</div>
              </div>
              <div>
                <div className="text-[10px] text-[#A1A1A1]">ADVANCES</div>
                <div className="text-emerald-400">{formatLKR(activeBilling.total_advances)}</div>
              </div>
              <div>
                <div className="text-[10px] text-[#A1A1A1]">BALANCE DUE</div>
                <div className="text-[#F5A623]">{formatLKR(activeBilling.balance_due)}</div>
              </div>
            </div>
            <div>
              <h3 className="mb-2 text-[10px] uppercase text-[#A1A1A1]">Expenses</h3>
              {(activeBilling.expenses || []).map((e) => (
                <div key={e.id} className="flex justify-between border-b border-white/5 py-1.5">
                  <span>{e.date} · {e.description}</span>
                  <span>{formatLKR(e.amount)}</span>
                </div>
              ))}
            </div>
            <div>
              <h3 className="mb-2 text-[10px] uppercase text-[#A1A1A1]">Advances</h3>
              {(activeBilling.advances || []).map((a) => (
                <div key={a.id} className="flex justify-between border-b border-white/5 py-1.5">
                  <span>{a.date} · {a.description}</span>
                  <span className="text-emerald-400">{formatLKR(a.amount)}</span>
                </div>
              ))}
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
