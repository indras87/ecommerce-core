export const rupiah = new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 });

export function formatRupiah(n: number): string {
  return rupiah.format(n);
}

export function formatPriceRange(min: number | null, max: number | null): string {
  if (min === null || max === null) return "";
  return min === max ? formatRupiah(min) : `${formatRupiah(min)} – ${formatRupiah(max)}`;
}
