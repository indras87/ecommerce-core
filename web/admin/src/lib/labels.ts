import { formatRupiah, type VoucherAdmin } from "@core/shared";

const label = (map: Record<string, string>) => (key: string) => map[key] ?? key;

export const orderStatusLabel = label({
  pending_payment: "Menunggu pembayaran",
  paid: "Dibayar",
  shipped: "Dikirim",
  delivered: "Diterima",
  cancelled: "Dibatalkan",
  refunded: "Dikembalikan dana",
});

export const paymentStatusLabel = label({
  pending: "Menunggu",
  paid: "Dibayar",
  failed: "Gagal",
  expired: "Kedaluwarsa",
  partially_refunded: "Refund sebagian",
  refunded: "Refund penuh",
});

export const shipmentStatusLabel = label({ pending: "Disiapkan", shipped: "Dikirim", in_transit: "Dalam perjalanan", delivered: "Diterima", failed: "Gagal" });

export const refundStatusLabel = label({ pending: "Diproses", succeeded: "Berhasil", failed: "Gagal" });

export const returnStatusLabel = label({
  requested: "Diajukan",
  approved: "Disetujui",
  shipped_back: "Dikirim balik",
  received: "Diterima toko",
  refunded: "Dana dikembalikan",
  rejected: "Ditolak",
  cancelled: "Dibatalkan",
});

export const eventLabel = label({
  order_created: "Pesanan dibuat",
  payment_paid: "Pembayaran berhasil",
  payment_failed: "Pembayaran gagal",
  payment_expired: "Pembayaran kedaluwarsa",
  payment_after_cancel: "Pembayaran diterima setelah pesanan dibatalkan",
  order_cancelled: "Pesanan dibatalkan",
  shipment_created: "Pengiriman dibuat",
  shipment_in_transit: "Paket dalam perjalanan",
  shipment_failed: "Pengiriman gagal",
  order_delivered: "Pesanan diterima",
  refund_created: "Refund dibuat",
  refund_succeeded: "Refund berhasil",
  refund_failed: "Refund gagal",
  stock_restocked: "Stok dikembalikan",
  return_requested: "Retur diajukan",
  return_approved: "Retur disetujui",
  return_rejected: "Retur ditolak",
  return_cancelled: "Retur dibatalkan",
  return_shipped_back: "Barang retur dikirim",
  return_received: "Barang retur diterima",
  return_refunded: "Dana retur dikembalikan",
});

/** Waktu API (UTC) ke waktu Indonesia (WIB). */
export function formatDateTime(iso: string): string {
  return new Date(iso).toLocaleString("id-ID", { timeZone: "Asia/Jakarta", dateStyle: "medium", timeStyle: "short" });
}

export const formatDate = (iso: string): string => new Date(iso).toLocaleDateString("id-ID", { timeZone: "Asia/Jakarta", dateStyle: "medium" });

/** "Potongan 10%, maksimal Rp 50.000" untuk ringkasan voucher. */
export function voucherSummary(v: Pick<VoucherAdmin, "type" | "value" | "maxDiscount">): string {
  if (v.type === "fixed") return `Potongan ${formatRupiah(v.value)}`;
  const base = v.type === "percentage" ? `Potongan ${v.value}%` : "Gratis ongkir";
  return v.maxDiscount ? `${base}, maksimal ${formatRupiah(v.maxDiscount)}` : base;
}

/** Saringan daftar ulasan; sama dengan adminFilters di backend/internal/review. */
export const reviewFilterLabel = label({ unreplied: "Belum dibalas", low: "Bintang 1–2", hidden: "Disembunyikan" });

export const reviewStatus = (r: { hidden: boolean; replied: boolean }): { label: string; tone: string } =>
  r.hidden ? { label: "Disembunyikan", tone: "badge-bad" } : r.replied ? { label: "Dibalas", tone: "badge-ok" } : { label: "Belum dibalas", tone: "badge-warn" };

export const returnStatusMessage = label({
  requested: "Pengajuan sedang ditinjau admin.",
  approved: "Silakan kirim barang dan isi nomor resi.",
  shipped_back: "Barang dalam perjalanan ke toko.",
  received: "Menunggu refund.",
  refunded: "Dana dikembalikan.",
  rejected: "Pengajuan ditolak.",
  cancelled: "Pengajuan dibatalkan.",
});

export const returnTimestampLabel = label({
  requestedAt: "Diajukan",
  approvedAt: "Disetujui",
  rejectedAt: "Ditolak",
  shippedBackAt: "Dikirim balik",
  receivedAt: "Diterima toko",
  refundedAt: "Dana dikembalikan",
  cancelledAt: "Dibatalkan",
});

export const voucherTypeLabel = label({ percentage: "Persen", fixed: "Nominal", free_shipping: "Gratis ongkir" });

export const movementReasonLabel = label({
  initial: "Stok awal",
  adjustment: "Penyesuaian",
  order_reserved: "Dipesan",
  order_released: "Pesanan batal",
  refund_restock: "Restock refund",
  return_restock: "Restock retur",
});

// Nada badge untuk status order dan retur: hijau = lancar, kuning = menunggu, merah = batal/gagal.
export function statusTone(status: string): string {
  if (["paid", "shipped", "delivered", "approved", "received"].includes(status)) return "badge-ok";
  if (["pending_payment", "requested", "shipped_back", "partially_refunded"].includes(status)) return "badge-warn";
  if (["cancelled", "expired", "rejected", "payment_failed"].includes(status)) return "badge-bad";
  return "";
}
