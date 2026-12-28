"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useSession } from "next-auth/react";
import { ArrowLeftIcon, PlusIcon } from "@heroicons/react/24/outline";
import { apiFetch, TASK_API, type Task } from "@/lib/api";

const STATUS_OPTIONS = ["pending", "start", "working on", "done"] as const;

export default function VehicleTasksPage() {
  const { status } = useSession();
  const { vehicleId } = useParams<{ vehicleId: string }>();
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [description, setDescription] = useState("");
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setTasks((await apiFetch<Task[]>(`${TASK_API}/vehicles/${vehicleId}/tasks`)) || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to fetch tasks");
    } finally {
      setLoading(false);
    }
  }, [vehicleId]);

  useEffect(() => {
    if (status === "authenticated") load();
    else if (status === "unauthenticated") {
      setError("Unauthorized access.");
      setLoading(false);
    }
  }, [status, load]);

  const createTask = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!description.trim()) return;
    setSaving(true);
    try {
      await apiFetch(`${TASK_API}/vehicles/${vehicleId}/tasks`, {
        method: "POST",
        body: JSON.stringify({ description }),
      });
      setDescription("");
      await load();
    } catch (err) {
      alert(err instanceof Error ? err.message : "Failed to create task");
    } finally {
      setSaving(false);
    }
  };

  const updateStatus = async (taskId: number, nextStatus: string) => {
    try {
      await apiFetch(`${TASK_API}/tasks/${taskId}/status`, {
        method: "PATCH",
        body: JSON.stringify({ status: nextStatus }),
      });
      await load();
    } catch (err) {
      alert(err instanceof Error ? err.message : "Failed to update status");
    }
  };

  return (
    <div className="mx-auto min-h-screen max-w-3xl space-y-8 bg-[#0B0B0B] p-10 text-[#D1D0C5]">
      <Link href="/admin/vehicles" className="inline-flex items-center gap-2 font-mono text-xs text-white/50 hover:text-white">
        <ArrowLeftIcon className="h-3.5 w-3.5" /> Back to Registry
      </Link>

      <div className="border-b border-white/10 pb-6">
        <h1 className="text-3xl font-medium text-white">Vehicle Tasks</h1>
        <p className="mt-2 font-mono text-xs text-[#A1A1A1]">Vehicle ID: #{vehicleId}</p>
      </div>

      {error && (
        <div className="rounded-sm border border-red-500/30 bg-red-500/10 p-3 font-mono text-xs text-red-400">
          {error}
        </div>
      )}

      <form onSubmit={createTask} className="flex gap-3 rounded-sm border border-white/10 bg-[#111111] p-4">
        <input
          required
          placeholder="New task description..."
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          className="flex-1 rounded-sm border border-white/10 bg-black px-3 py-2 font-mono text-xs text-white focus:border-[#F5A623] focus:outline-none"
        />
        <button
          type="submit"
          disabled={saving}
          className="inline-flex items-center gap-1.5 rounded-sm bg-[#F5A623] px-4 py-2 font-mono text-xs uppercase text-black disabled:opacity-50"
        >
          <PlusIcon className="h-4 w-4" /> Add Task
        </button>
      </form>

      {loading ? (
        <div className="h-32 animate-pulse rounded-sm bg-white/5" />
      ) : tasks.length === 0 ? (
        <div className="rounded-sm border border-dashed border-white/10 p-10 text-center font-mono text-xs text-[#A1A1A1]">
          No tasks registered.
        </div>
      ) : (
        <div className="space-y-3">
          {tasks.map((t) => (
            <div key={t.ID} className="flex items-center justify-between gap-4 rounded-sm border border-white/10 bg-[#111111] p-4">
              <div>
                <p className="text-sm text-white">{t.description}</p>
                <span className="font-mono text-[11px] text-[#A1A1A1]">{t.task_number}</span>
              </div>
              <select
                value={t.status}
                onChange={(e) => updateStatus(t.ID, e.target.value)}
                className="rounded-sm border border-white/15 bg-black px-3 py-1.5 font-mono text-xs text-[#F5A623]"
              >
                {STATUS_OPTIONS.map((opt) => (
                  <option key={opt} value={opt}>
                    {opt}
                  </option>
                ))}
              </select>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
