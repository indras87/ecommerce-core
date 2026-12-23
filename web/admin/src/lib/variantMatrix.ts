import { MAX_PRODUCT_PHOTOS } from "@core/shared";

export interface VariantRow {
  /** Ada = varian yang sudah tersimpan; stok hanya diubah di halaman Stok. */
  id?: number;
  size: string;
  color: string;
  sku: string;
  price: number;
  stock: number;
}

export interface ProductInput {
  name: string;
  shortDescription: string;
  description: string;
  categorySlug: string;
  weightGrams: number;
  images: Record<string, string>;
  photos: string[];
  variants: VariantRow[];
}

export const defaultSku = (prefix: string, size: string, color: string) => [prefix, size, color].join("-").toUpperCase().replace(/[^A-Z0-9._-]/g, "");

/** Pindahkan foto ke kiri (-1) atau kanan (1); di ujung daftar tidak berubah. */
export function movePhoto(photos: string[], i: number, step: -1 | 1): string[] {
  const j = i + step;
  if (j < 0 || j >= photos.length) return photos;
  const next = [...photos];
  [next[i], next[j]] = [next[j], next[i]];
  return next;
}

/** Satu baris per ukuran × warna; baris yang sudah ada dipertahankan, baris baru diberi SKU bawaan. */
export function buildMatrix(sizes: string[], colors: string[], existing: VariantRow[], skuPrefix: string): VariantRow[] {
  return sizes.flatMap((size) =>
    colors.map((color) => existing.find((r) => r.size === size && r.color === color) ?? { size, color, sku: defaultSku(skuPrefix, size, color), price: 0, stock: 0 }),
  );
}

export const applySamePrice = (rows: VariantRow[], price: number): VariantRow[] => rows.map((r) => ({ ...r, price }));

const len = (s: string) => [...s.trim()].length;
const inRange = (n: number, lo: number, hi: number) => Number.isInteger(n) && n >= lo && n <= hi;

// Aturan sama dengan catalog.ProductInput/VariantInput di backend. Kunci error: field produk,
// `image:<warna>`, `variants`, dan `variant:<ukuran>:<warna>:<field>`. Kosong = valid.
export function validateProduct(p: ProductInput): Record<string, string> {
  const e: Record<string, string> = {};
  if (!inRange(len(p.name), 1, 120)) e.name = "Harus 1 sampai 120 karakter";
  if (!inRange(len(p.shortDescription), 1, 60)) e.shortDescription = "Harus 1 sampai 60 karakter";
  if (!inRange(len(p.description), 1, 5000)) e.description = "Harus 1 sampai 5000 karakter";
  if (!p.categorySlug) e.categorySlug = "Pilih kategori";
  if (!inRange(p.weightGrams, 1, 100000)) e.weightGrams = "Harus 1 sampai 100000 gram";
  if (p.photos.length > MAX_PRODUCT_PHOTOS) e.photos = `Maksimal ${MAX_PRODUCT_PHOTOS} foto`;
  if (!inRange(p.variants.length, 1, 100)) e.variants = "Harus 1 sampai 100 varian";
  const skus = new Set<string>();
  for (const v of p.variants) {
    const k = `variant:${v.size}:${v.color}:`;
    if (!/^[A-Za-z0-9._-]{1,64}$/.test(v.sku)) e[k + "sku"] = "1 sampai 64 karakter: huruf, angka, titik, garis bawah, atau strip";
    else if (skus.has(v.sku)) e[k + "sku"] = "SKU ganda";
    skus.add(v.sku);
    if (!inRange(v.price, 1, 100000000)) e[k + "price"] = "Harus 1 sampai 100.000.000";
    if (!inRange(v.stock, 0, 100000)) e[k + "stock"] = "Harus 0 sampai 100.000";
    if (!/^https:\/\//.test(p.images[v.color] ?? "")) e[`image:${v.color}`] = "Unggah gambar untuk warna ini";
  }
  return e;
}
