"use client";

import { useState } from "react";
import { useSession } from "next-auth/react";
import { TrashIcon, UserPlusIcon } from "@heroicons/react/24/outline";
import { Modal } from "@/components/ui/Modal";

interface AdminUser {
  id: string;
  username: string;
  email: string;
  roles: string[];
}

const PERMISSIONS = [
  { id: "admin:registry", label: "Registry Access" },
  { id: "admin:billing", label: "Billing Access" },
  { id: "admin:customers", label: "Customer Directory Access" },
];

export default function UserManagementPage() {
  const { data: session } = useSession();
  const [users, setUsers] = useState<AdminUser[]>([
    { id: "1", username: "super.admin", email: "root@makabasla.com", roles: ["super_admin"] },
    { id: "2", username: "staff.john", email: "john@makabasla.com", roles: ["admin:registry"] },
  ]);
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState({ username: "", email: "", roles: [] as string[] });

  if (!session?.isSuperAdmin) {
    return (
      <div className="p-12 font-mono text-xs uppercase tracking-widest text-[#646669]">
        Access restricted. Super admin credentials required.
      </div>
    );
  }

  const toggleRole = (role: string) =>
    setForm((prev) => ({
      ...prev,
      roles: prev.roles.includes(role)
        ? prev.roles.filter((r) => r !== role)
        : [...prev.roles, role],
    }));

  const createUser = (e: React.FormEvent) => {
    e.preventDefault();
    setUsers((prev) => [...prev, { id: String(Date.now()), ...form }]);
    setForm({ username: "", email: "", roles: [] });
    setOpen(false);
  };

  return (
    <div className="mx-auto max-w-[1240px] space-y-8 p-10 text-[#D1D0C5]">
      <div className="flex items-end justify-between border-b border-[#1A1A1A] pb-8">
        <div>
          <h1 className="text-3xl font-medium text-white">User Management</h1>
          <p className="mt-2 font-mono text-xs uppercase tracking-widest text-[#646669]">
            Manage staff accounts and permissions
          </p>
        </div>
        <button
          type="button"
          onClick={() => setOpen(true)}
          className="inline-flex items-center gap-2 rounded-sm border border-[#F5A623]/40 px-4 py-2 font-mono text-xs uppercase text-[#F5A623] hover:bg-[#F5A623] hover:text-black"
        >
          <UserPlusIcon className="h-4 w-4" /> Create User
        </button>
      </div>

      <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3">
        {users.map((u) => (
          <div key={u.id} className="rounded-sm border border-white/10 bg-[#141414] p-6">
            <div className="flex items-start justify-between">
              <div>
                <h2 className="font-mono text-sm text-white">{u.username}</h2>
                <p className="mt-1 font-mono text-xs text-[#A1A1A1]">{u.email}</p>
              </div>
              {!u.roles.includes("super_admin") && (
                <button
                  type="button"
                  onClick={() => setUsers((prev) => prev.filter((x) => x.id !== u.id))}
                  className="text-[#A1A1A1] hover:text-red-400"
                >
                  <TrashIcon className="h-4 w-4" />
                </button>
              )}
            </div>
            <div className="mt-4 flex flex-wrap gap-1.5">
              {u.roles.map((r) => (
                <span key={r} className="rounded-sm bg-white/5 px-2 py-1 font-mono text-[10px] text-[#F5A623]">
                  {r}
                </span>
              ))}
            </div>
          </div>
        ))}
      </div>

      <Modal open={open} onClose={() => setOpen(false)} title="Create Staff Account">
        <form onSubmit={createUser} className="space-y-3">
          <input
            required
            placeholder="Username"
            value={form.username}
            onChange={(e) => setForm({ ...form, username: e.target.value })}
            className="w-full rounded-sm border border-white/10 bg-black px-3 py-2 font-mono text-xs text-white"
          />
          <input
            required
            type="email"
            placeholder="Email"
            value={form.email}
            onChange={(e) => setForm({ ...form, email: e.target.value })}
            className="w-full rounded-sm border border-white/10 bg-black px-3 py-2 font-mono text-xs text-white"
          />
          <div className="space-y-2 pt-1">
            {PERMISSIONS.map((p) => (
              <label key={p.id} className="flex items-center gap-2 font-mono text-xs">
                <input
                  type="checkbox"
                  checked={form.roles.includes(p.id)}
                  onChange={() => toggleRole(p.id)}
                />
                <span>{p.label}</span>
              </label>
            ))}
          </div>
          <div className="flex justify-end gap-3 pt-2">
            <button type="button" onClick={() => setOpen(false)} className="px-3 py-2 font-mono text-xs text-[#A1A1A1]">
              Cancel
            </button>
            <button type="submit" className="rounded-sm bg-[#F5A623] px-4 py-2 font-mono text-xs uppercase text-black">
              Create
            </button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
