export interface VoucherInput {
  /** Hanya saat membuat; kode tidak bisa diubah. */
  code?: string;
  type: "percentage" | "fixed" | "free_shipping";
  value: number;
  maxDiscount: number | null;
  minSubtotal: number;
  /** ISO UTC; kosong jika belum diisi. */
  startsAt: string;
  endsAt: string;
  usageLimit: number | null;
  perUserLimit: number | null;
}

const int = Number.isInteger;

// Aturan sama dengan voucher.Input/CreateInput.Validate di backend. Pesan kosong = valid.
export function validateVoucher(v: VoucherInput): Record<string, string> {
  const e: Record<string, string> = {};
  if (v.code !== undefined && !/^[A-Za-z0-9_-]{3,32}$/.test(v.code.trim())) e.code = "3 sampai 32 karakter: huruf, angka, strip, atau garis bawah";
  if (v.type === "percentage" && !(int(v.value) && v.value >= 1 && v.value <= 100)) e.value = "Persen harus 1 sampai 100";
  else if (v.type === "fixed" && !(int(v.value) && v.value >= 1 && v.value <= 100_000_000)) e.value = "Nominal harus 1 sampai 100.000.000";
  else if (v.type === "free_shipping" && v.value !== 0) e.value = "Gratis ongkir bernilai 0";
  if (v.maxDiscount !== null) {
    if (v.type === "fixed") e.maxDiscount = "Tidak berlaku untuk voucher nominal";
    else if (!(int(v.maxDiscount) && v.maxDiscount >= 1 && v.maxDiscount <= 100_000_000)) e.maxDiscount = "Harus 1 sampai 100.000.000";
  }
  if (!(int(v.minSubtotal) && v.minSubtotal >= 0 && v.minSubtotal <= 100_000_000_000)) e.minSubtotal = "Harus 0 atau lebih";
  const s = Date.parse(v.startsAt);
  const en = Date.parse(v.endsAt);
  if (Number.isNaN(s) || Number.isNaN(en) || s >= en) e.endsAt = "Tanggal mulai dan berakhir wajib diisi, mulai harus sebelum berakhir";
  for (const k of ["usageLimit", "perUserLimit"] as const) {
    const n = v[k];
    if (n !== null && !(int(n) && n >= 1 && n <= 2_147_483_647)) e[k] = "Harus 1 atau lebih";
  }
  return e;
}

/** Nilai `<input type="datetime-local">` (waktu lokal) ke ISO UTC; kosong atau tidak valid jadi "". */
export function localToIso(local: string): string {
  const d = new Date(local);
  return local && !Number.isNaN(d.getTime()) ? d.toISOString() : "";
}

/** ISO UTC ke nilai `datetime-local` (waktu lokal). */
export function isoToLocal(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`;
}
