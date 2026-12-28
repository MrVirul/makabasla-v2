"use client";

import { useState } from "react";
import Image from "next/image";
import Link from "next/link";
import { signIn, signOut, useSession } from "next-auth/react";
import {
  ArrowLeftIcon,
  Bars3Icon,
  EyeIcon,
  EyeSlashIcon,
  LockClosedIcon,
  UserIcon,
} from "@heroicons/react/24/outline";
import { AdminSidebar } from "@/components/admin/AdminSidebar";

export default function AdminLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  const { data: session, status } = useSession();
  const [collapsed, setCollapsed] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState("");
  const [formData, setFormData] = useState({ username: "", password: "" });

  const handleAdminLogin: React.FormEventHandler<HTMLFormElement> = async (e) => {
    e.preventDefault();
    setIsLoading(true);
    setError("");
    try {
      const res = await signIn("credentials", { ...formData, redirect: false });
      if (res?.error) setError("Invalid username or password.");
    } catch {
      setError("System error occurred.");
    } finally {
      setIsLoading(false);
    }
  };

  if (status === "loading") {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[#0B0B0B]">
        <div className="h-5 w-5 animate-spin rounded-full border-2 border-[#1A1A1A] border-t-[#F5A623]" />
      </div>
    );
  }

  if (!session?.isAdmin) {
    return (
      <div className="relative flex min-h-screen items-center justify-center bg-[#0B0B0B] text-white/90">
        <Link
          href="/"
          className="absolute left-10 top-10 flex items-center gap-2 font-mono text-[10px] uppercase tracking-[0.2em] text-white/70 hover:text-white"
        >
          <ArrowLeftIcon className="h-4 w-4" /> Back
        </Link>

        <div className="w-full max-w-sm p-8">
          <h1 className="text-center text-2xl font-light tracking-[0.2em] text-white">
            STAFF LOGIN
          </h1>
          <div className="mx-auto mb-10 mt-4 h-px w-12 bg-[#F5A623]" />

          <form onSubmit={handleAdminLogin} className="space-y-6">
            {error && (
              <div className="rounded-sm border border-[#FF453A]/40 bg-[#FF453A]/10 px-4 py-3 font-mono text-[10px] uppercase tracking-wider text-[#FF453A]">
                {error}
              </div>
            )}
            {session && (
              <div className="space-y-2 rounded-sm border border-[#F5A623]/40 bg-[#F5A623]/10 px-4 py-3 font-mono text-[10px] text-[#F5A623]">
                <p className="uppercase">Access Denied — signed in as standard account.</p>
                <div className="flex gap-4">
                  <button
                    type="button"
                    onClick={() => signOut({ redirect: true, callbackUrl: "/webstore" })}
                    className="border-b border-[#F5A623]/50 hover:text-white"
                  >
                    SIGN OUT
                  </button>
                  <Link href="/webstore" className="border-b border-white/20 text-white/60 hover:text-white">
                    WEBSTORE
                  </Link>
                </div>
              </div>
            )}

            <div className="relative">
              <UserIcon className="absolute left-0 top-1/2 h-4 w-4 -translate-y-1/2 text-white/60" />
              <input
                type="text"
                placeholder="USERNAME"
                required
                value={formData.username}
                onChange={(e) => setFormData({ ...formData, username: e.target.value })}
                className="h-12 w-full border-b border-white/20 bg-transparent px-8 font-mono text-xs text-white placeholder:text-white/40 focus:border-[#F5A623] focus:outline-none"
              />
            </div>

            <div className="relative">
              <LockClosedIcon className="absolute left-0 top-1/2 h-4 w-4 -translate-y-1/2 text-white/60" />
              <input
                type={showPassword ? "text" : "password"}
                placeholder="PASSWORD"
                required
                value={formData.password}
                onChange={(e) => setFormData({ ...formData, password: e.target.value })}
                className="h-12 w-full border-b border-white/20 bg-transparent px-8 font-mono text-xs text-white placeholder:text-white/40 focus:border-[#F5A623] focus:outline-none"
              />
              <button
                type="button"
                onClick={() => setShowPassword((s) => !s)}
                className="absolute right-0 top-1/2 -translate-y-1/2 text-white/50 hover:text-white"
              >
                {showPassword ? <EyeSlashIcon className="h-4 w-4" /> : <EyeIcon className="h-4 w-4" />}
              </button>
            </div>

            <button
              type="submit"
              disabled={isLoading}
              className="mt-4 h-12 w-full border border-white/30 font-mono text-xs uppercase tracking-[0.3em] text-white hover:border-white hover:bg-white/10 disabled:opacity-50"
            >
              {isLoading ? "SIGNING IN..." : "LOGIN"}
            </button>
          </form>
        </div>
      </div>
    );
  }

  return (
    <div className="flex min-h-screen bg-[#0B0B0B] text-[#D1D0C5]">
      <AdminSidebar collapsed={collapsed} />
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="no-print sticky top-0 z-40 flex h-16 items-center justify-between border-b border-[#1A1A1A] bg-[#0B0B0B] px-6">
          <button
            type="button"
            onClick={() => setCollapsed((c) => !c)}
            aria-label="Toggle sidebar"
            className="text-[#A1A1A1] hover:text-white"
          >
            <Bars3Icon className="h-5 w-5" />
          </button>

          <div className="flex items-center gap-3">
            <div className="hidden flex-col items-end md:flex">
              <span className="font-mono text-xs lowercase text-[#D1D0C5]">{session.user?.name}</span>
              <span className="font-mono text-[10px] uppercase tracking-widest text-[#F5A623]">
                Administrator
              </span>
            </div>
            <div className="relative flex h-8 w-8 items-center justify-center overflow-hidden rounded-sm border border-[#1A1A1A] bg-[#1A1A1A] font-mono text-xs font-bold uppercase text-[#F5A623]">
              {session.user?.image ? (
                <Image src={session.user.image} alt={session.user.name || "Admin"} fill className="object-cover" />
              ) : (
                session.user?.name?.charAt(0)
              )}
            </div>
          </div>
        </header>
        <main className="flex-1 overflow-x-hidden">{children}</main>
      </div>
    </div>
  );
}
