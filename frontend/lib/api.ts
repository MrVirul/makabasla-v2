export const GATEWAY_URL =
  process.env.NEXT_PUBLIC_API_GATEWAY_URL || "http://127.0.0.1:8080";

export const IAM_API = `${GATEWAY_URL}/api/auth/api/v1`;
export const BILLING_API = `${GATEWAY_URL}/api/billing`;
export const TASK_API = `${GATEWAY_URL}/api/task/api/v1`;
export const WEBSTORE_API = `${GATEWAY_URL}/api/webstore/api/v1/webstore`;

export interface Customer {
  id: string;
  name: string;
  email: string;
  phone: string;
  image_url?: string;
  created_at?: string;
  vehicles?: Vehicle[];
}

export interface Vehicle {
  id: number;
  make: string;
  model: string;
  year: number;
  color: string;
  plate_number: string;
  image_url?: string;
  customer?: Customer;
  has_billing?: boolean;
}

export interface LedgerEntry {
  id: string;
  date: string;
  description: string;
  amount: number;
}

export interface BillingData {
  id: string;
  vehicle_id: number;
  plate_number?: string;
  expenses: LedgerEntry[];
  advances: LedgerEntry[];
  total_expenses: number;
  total_advances: number;
  balance_due: number;
  created_at?: string;
}

export interface DashboardOverview {
  range: "weekly" | "monthly" | "yearly";
  stats: {
    revenue: number;
    advances: number;
    balance: number;
    active_cycles: number;
    settled_cycles: number;
    collection_rate: number;
    total_vehicles: number;
  };
  series: { name: string; income: number; expenses: number }[];
  distribution: { name: string; value: number; fill: string }[];
  vehicles: Vehicle[];
  billings: BillingData[];
}

export interface ProfileSummary {
  profile: Customer & { vehicles: Vehicle[] };
  billings: Record<number, BillingData>;
}

export interface Product {
  id: number;
  name: string;
  description: string;
  category: string;
  price: number;
  stock: number;
  imageUrl?: string;
}

export interface Task {
  ID: number;
  vehicle_id: number;
  task_number: string;
  description: string;
  status: string;
}

export async function apiFetch<T>(
  url: string,
  options: RequestInit & { token?: string } = {},
): Promise<T> {
  const { token, headers, ...rest } = options;
  const res = await fetch(url, {
    ...rest,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(headers as Record<string, string> | undefined),
    },
  });
  if (!res.ok) {
    const text = await res.text().catch(() => res.statusText);
    throw new Error(text || `Request failed (${res.status})`);
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

export const formatLKR = (n: number) =>
  `LKR ${(n || 0).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;

export function formatPhone(phone?: string | null) {
  if (!phone) return "not assigned";
  const m = phone.replace(/\D/g, "").match(/^(\d{3})(\d{3})(\d{4})$/);
  return m ? `${m[1]} ${m[2]} ${m[3]}` : phone;
}
