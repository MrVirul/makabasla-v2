"use client";

import { BILLING_API } from "@/lib/api";

export default function AdminLetterheadPage() {
  const src = `${BILLING_API}/letterhead`;
  return (
    <div className="flex min-h-[calc(100vh-4rem)] flex-col bg-[#0B0B0B]">
      <div className="flex items-center justify-between border-b border-white/10 px-6 py-3 font-mono text-xs text-[#A1A1A1]">
        <span>Go Billing Document Engine · Official Letterhead</span>
        <a
          href={src}
          target="_blank"
          rel="noreferrer"
          className="rounded-sm border border-[#F5A623]/40 px-3 py-1.5 text-[#F5A623] hover:bg-[#F5A623] hover:text-black"
        >
          Open Printable View
        </a>
      </div>
      <iframe title="Makabasla Letterhead" src={src} className="w-full flex-1 border-0 bg-[#0B0B0B]" />
    </div>
  );
}
