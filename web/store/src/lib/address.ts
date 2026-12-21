import type { Address } from "@core/shared";

export type AddressInput = Omit<Address, "areaId">;

// Aturan sama dengan shipping.Address.Validate di backend. Pesan kosong = valid.
const hasControl = (s: string) => /\p{Cc}/u.test(s);

function between(v: string, lo: number, hi: number): string {
  if (hasControl(v)) return "Tidak boleh berisi karakter kontrol";
  const n = [...v.trim()].length;
  return n < lo || n > hi ? `Harus ${lo} sampai ${hi} karakter` : "";
}

export function validateAddress(a: AddressInput): Record<string, string> {
  const errors: Record<string, string> = {};
  const set = (k: string, msg: string) => {
    if (msg) errors[k] = msg;
  };
  set("recipientName", between(a.recipientName, 2, 100));
  if (!/^[0-9]{9,15}$/.test(a.phone) || !/^(0|62)/.test(a.phone)) set("phone", "Harus 9 sampai 15 digit dan diawali 0 atau 62");
  set("address", between(a.address, 5, 255));
  set("district", between(a.district, 2, 100));
  set("city", between(a.city, 2, 100));
  set("province", between(a.province, 2, 100));
  if (!/^[0-9]{5}$/.test(a.postalCode)) set("postalCode", "Harus 5 digit angka");
  return errors;
}
