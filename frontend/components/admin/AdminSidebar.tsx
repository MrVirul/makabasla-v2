"use client";

import Image from "next/image";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { signOut, useSession } from "next-auth/react";
import {
  ArrowRightStartOnRectangleIcon,
  Cog6ToothIcon,
  DocumentTextIcon,
  ShoppingBagIcon,
  Squares2X2Icon,
  TruckIcon,
  UsersIcon,
} from "@heroicons/react/24/outline";

const navItems = [
  { title: "Dashboard", url: "/admin", icon: Squares2X2Icon, perm: "admin:dashboard" },
  { title: "Customers", url: "/admin/customers", icon: UsersIcon, perm: "admin:customers" },
  { title: "Vehicles", url: "/admin/vehicles", icon: TruckIcon, perm: "admin:registry" },
  { title: "Letterhead", url: "/admin/letterhead", icon: DocumentTextIcon, perm: "admin:dashboard" },
  { title: "Users", url: "/admin/profile", icon: Cog6ToothIcon, perm: "super_admin" },
  { title: "Webstore", url: "/admin/webstore", icon: ShoppingBagIcon, perm: "admin:dashboard" },
];

export function AdminSidebar({ collapsed }: Readonly<{ collapsed: boolean }>) {
  const pathname = usePathname();
  const { data: session } = useSession();
  const roles = session?.roles || [];
  const isSuperAdmin = !!session?.isSuperAdmin;

  const items = navItems.filter(
    (item) => isSuperAdmin || item.perm === "admin:dashboard" || roles.includes(item.perm),
  );

  return (
    <aside
      className={`no-print flex shrink-0 flex-col border-r border-[#1A1A1A] bg-[#0B0B0B] transition-all duration-200 ${
        collapsed ? "w-16" : "w-60"
      }`}
    >
      <div className="flex h-16 items-center gap-3 border-b border-[#1A1A1A] px-4">
        <Image
          src="/home/common/logo1.png"
          alt="Makabasla"
          width={140}
          height={36}
          className="h-8 w-auto object-contain"
          priority
        />
        {!collapsed && (
          <span className="truncate font-mono text-[10px] uppercase tracking-widest text-[#D1D0C5]">
            {isSuperAdmin ? "System Admin" : "Staff"}
          </span>
        )}
      </div>

      <nav className="flex-1 space-y-1 p-3">
        {items.map((item) => {
          const active = pathname === item.url;
          return (
            <Link
              key={item.url}
              href={item.url}
              title={item.title}
              className={`flex items-center gap-3 rounded-sm px-3 py-3 font-mono text-xs lowercase transition-colors ${
                active
                  ? "bg-[#1A1A1A] text-[#F5A623]"
                  : "text-[#A1A1A1] hover:bg-[#1A1A1A]/50 hover:text-[#D1D0C5]"
              }`}
            >
              <item.icon className="h-5 w-5 shrink-0 stroke-[1.5]" />
              {!collapsed && <span>{item.title}</span>}
            </Link>
          );
        })}
      </nav>

      <div className="border-t border-[#1A1A1A] p-3">
        <button
          type="button"
          onClick={() => signOut({ callbackUrl: "/admin" })}
          className="flex w-full items-center gap-3 px-3 py-3 font-mono text-xs lowercase text-[#A1A1A1] hover:text-[#F5A623]"
        >
          <ArrowRightStartOnRectangleIcon className="h-5 w-5 shrink-0 stroke-[1.5]" />
          {!collapsed && <span>logout</span>}
        </button>
      </div>
    </aside>
  );
}
