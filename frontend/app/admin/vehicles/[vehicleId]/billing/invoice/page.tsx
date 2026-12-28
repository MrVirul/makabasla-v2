"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { BILLING_API } from "@/lib/api";

export default function VehicleInvoicePage() {
  const { vehicleId } = useParams<{ vehicleId: string }>();
  const src = `${BILLING_API}/${vehicleId}/invoice`;

  return (
    <div className="flex min-h-[calc(100vh-4rem)] flex-col bg-[#0B0B0B]">
      <div className="flex items-center justify-between border-b border-white/10 px-6 py-3 font-mono text-xs text-[#A1A1A1]">
        <Link href={`/admin/vehicles/${vehicleId}/billing`} className="hover:text-white">
          ← Back to Billing Ledger
        </Link>
        <a
          href={src}
          target="_blank"
          rel="noreferrer"
          className="rounded-sm border border-[#F5A623]/40 px-3 py-1.5 text-[#F5A623] hover:bg-[#F5A623] hover:text-black"
        >
          Open Printable Invoice
        </a>
      </div>
      <iframe
        title={`Invoice Vehicle ${vehicleId}`}
        src={src}
        className="w-full flex-1 border-0 bg-[#0B0B0B]"
      />
    </div>
  );
}
