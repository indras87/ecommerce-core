import { SIZES, formatPriceRange, formatRupiah, type Variant } from "@core/shared";

const sizeOrder: readonly string[] = SIZES;

export function sizesOf(variants: Variant[]): string[] {
  const set = new Set(variants.map((v) => v.size));
  return [...set].sort((a, b) => sizeOrder.indexOf(a) - sizeOrder.indexOf(b));
}

export function colorsOf(variants: Variant[]): string[] {
  return [...new Set(variants.map((v) => v.color))];
}

export function findVariant(variants: Variant[], size: string | null, color: string | null): Variant | undefined {
  if (!size || !color) return undefined;
  return variants.find((v) => v.size === size && v.color === color);
}

export function isSoldOut(v: Variant | undefined): boolean {
  return !v || v.stock <= 0;
}

/** Tanpa pilihan lengkap: rentang harga semua varian. Dengan pilihan: harga varian itu saja. */
export function priceLabel(variants: Variant[], selected?: Variant): string {
  if (selected) return formatRupiah(selected.price);
  if (variants.length === 0) return "";
  const prices = variants.map((v) => v.price);
  return formatPriceRange(Math.min(...prices), Math.max(...prices));
}
