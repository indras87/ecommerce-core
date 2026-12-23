import type { OrderView } from "@core/shared";

export interface PaidInfo {
  /** Waktu pembayaran diterima; waktu pesanan dibuat bila catatannya tidak ada. */
  paidAt: string;
  reference: string;
  method: string;
}

const text = (v: unknown) => (typeof v === "string" ? v : "");

/** Data pembayaran untuk struk, dari riwayat pesanan. Pesanan lama belum mencatat metode, jadi bisa kosong. */
export function paidInfo(order: Pick<OrderView, "createdAt" | "events">): PaidInfo {
  const paid = order.events.find((e) => e.type === "payment_paid" || e.type === "payment_after_cancel");
  return { paidAt: paid?.createdAt ?? order.createdAt, reference: text(paid?.data?.reference), method: text(paid?.data?.method) };
}

export const itemCount = (order: Pick<OrderView, "items">) => order.items.reduce((n, i) => n + i.quantity, 0);
