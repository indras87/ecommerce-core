import { RETURN_REASONS } from "@core/shared";

export interface ReturnInput {
  /** Hanya item yang dipilih; `max` = jumlah dibeli (sisa setelah retur lain dicek backend). */
  items: { orderItemId: number; quantity: number; max: number }[];
  reason: string;
  description: string;
  photoUrls: string[];
}

export const MAX_PHOTOS = 3;

// Aturan sama dengan returns.validateSubmit di backend. Pesan kosong = valid.
export function validateReturn(input: ReturnInput): Record<string, string> {
  const errors: Record<string, string> = {};
  if (input.items.length < 1) errors.items = "Pilih minimal 1 barang";
  else if (input.items.some((i) => !Number.isInteger(i.quantity) || i.quantity < 1 || i.quantity > i.max)) errors.items = "Jumlah retur tidak valid";
  if (!(RETURN_REASONS as readonly string[]).includes(input.reason)) errors.reason = "Pilih alasan retur";
  const n = [...input.description.trim()].length;
  if (n < 10 || n > 1000) errors.description = "Deskripsi harus 10 sampai 1000 karakter";
  if (input.photoUrls.length > MAX_PHOTOS) errors.photoUrls = `Maksimal ${MAX_PHOTOS} foto`;
  return errors;
}
