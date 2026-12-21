export interface RefundInput {
  amount: number;
  reason: string;
  restock: { orderItemId: number; quantity: number }[];
}

export interface RefundOrder {
  refundableAmount: number;
  items: { id: number; quantity: number }[];
}

// Batas restock memakai jumlah dibeli; `OrderView` tidak memuat jumlah yang sudah di-restock, jadi sisa
// dicek backend (422 restock_exceeds). Aturan lain sama dengan refund.Service. Pesan kosong = valid.
export function validateRefund(input: RefundInput, order: RefundOrder): Record<string, string> {
  const e: Record<string, string> = {};
  if (!Number.isInteger(input.amount) || input.amount < 1 || input.amount > order.refundableAmount) e.amount = `Jumlah harus 1 sampai ${order.refundableAmount}`;
  const n = [...input.reason.trim()].length;
  if (n < 3 || n > 500) e.reason = "Alasan harus 3 sampai 500 karakter";
  for (const r of input.restock) {
    const item = order.items.find((i) => i.id === r.orderItemId);
    if (!item || !Number.isInteger(r.quantity) || r.quantity < 1 || r.quantity > item.quantity) e[`restock:${r.orderItemId}`] = `Restock harus 1 sampai ${item?.quantity ?? 0}`;
  }
  return e;
}

/** Alasan untuk "Batalkan & refund": 3-500 karakter, sama dengan refund.validReason. */
export const validReason = (reason: string): boolean => {
  const n = [...reason.trim()].length;
  return n >= 3 && n <= 500;
};
