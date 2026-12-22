export type PaymentOutcome = "success" | "pending" | "expired" | "failed";

// Pembayaran yang pernah berhasil tetap "berhasil" walau kemudian direfund (sebagian atau penuh).
export function paymentOutcome(status: string): PaymentOutcome {
  if (status === "pending") return "pending";
  if (status === "paid" || status === "partially_refunded" || status === "refunded") return "success";
  return status === "expired" ? "expired" : "failed";
}
