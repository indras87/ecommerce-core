import { BANNER_SLOTS, type Banner, type BannerField } from "@core/shared";

export type BannerInput = Omit<Banner, "id" | "product"> & { productId: number | null };

const MAX: Partial<Record<BannerField, number>> = {
  heading: 60, label: 60, title: 80, body: 200, imageAlt: 150, buttonLabel: 30, button2Label: 30, imageUrl: 2048, image2Url: 2048, linkUrl: 500, link2Url: 500,
};

export const emptyBanner = (slot: string): BannerInput => ({
  slot, heading: "", label: "", title: "", body: "", imageUrl: "", image2Url: "", imageAlt: "", buttonLabel: "", linkUrl: "",
  button2Label: "", link2Url: "", productId: null, sortOrder: 0, isActive: true,
});

const safe = (v: string) => !/[\\\s]/.test(v);
const isHttps = (v: string) => safe(v) && URL.canParse(v) && new URL(v).protocol === "https:";
const isLink = (v: string) => (v.startsWith("/") ? safe(v) && !v.startsWith("//") : isHttps(v));

/** Rapikan spasi dan kosongkan kolom yang tidak dipakai slot, supaya sisa isian slot lain tidak ikut tersimpan. */
export function normalizeBanner(b: BannerInput): BannerInput {
  const used = BANNER_SLOTS.find((s) => s.slot === b.slot)?.fields ?? {};
  const out = { ...b, productId: "productId" in used ? b.productId : null };
  for (const k of Object.keys(MAX) as (keyof typeof MAX & keyof Banner)[]) (out[k] as string) = k in used ? String(b[k]).trim() : "";
  return out;
}

// Aturan sama dengan banner.Input.Validate di backend. Pesan kosong = valid.
export function validateBanner(b: BannerInput): Record<string, string> {
  const e: Record<string, string> = {};
  const slot = BANNER_SLOTS.find((s) => s.slot === b.slot);
  if (!slot) return { slot: "Pilih letak banner" };
  const text = b as unknown as Record<string, string>;
  for (const [k, max] of Object.entries(MAX)) if ([...text[k]].length > max) e[k] = `Maksimal ${max} karakter`;
  for (const k of ["imageUrl", "image2Url"]) if (text[k] && !isHttps(text[k])) e[k] = "Gambar harus berupa URL https://";
  for (const k of ["linkUrl", "link2Url"]) if (text[k] && !isLink(text[k])) e[k] = "Tautan harus diawali / atau https://";
  if (b.buttonLabel && !b.linkUrl && b.productId === null) e.linkUrl = "Tombol butuh tautan atau produk";
  if (b.button2Label && !b.link2Url) e.link2Url = "Tombol kedua butuh tautan";
  if (!Number.isInteger(b.sortOrder) || b.sortOrder < 0 || b.sortOrder > 9999) e.sortOrder = "Harus 0 sampai 9999";
  for (const k of slot.required) if (!text[k]) e[k] = "Wajib diisi";
  return e;
}

/** Status tiap banner dalam satu slot yang sudah terurut: hanya `show` banner aktif pertama yang tampil di store. */
export function bannerStatus(items: { id: number; isActive: boolean }[], show: number): Record<number, "Tampil" | "Cadangan" | "Nonaktif"> {
  let shown = 0;
  return Object.fromEntries(items.map((b) => [b.id, !b.isActive ? "Nonaktif" : shown++ < show ? "Tampil" : "Cadangan"]));
}
