/** Waktu promo diisi dan ditampilkan dalam WIB (UTC+7, tanpa DST). */
export const toWibInput = (iso: string): string => new Date(new Date(iso).getTime() + 7 * 3600_000).toISOString().slice(0, 16);
export const fromWibInput = (value: string): string => (value ? new Date(`${value}:00+07:00`).toISOString() : "");
/** Sama dengan sale_price di database: dibulatkan ke bawah ke Rp100. */
export const salePrice = (price: number, percent: number): number => Math.max(Math.floor((price * (100 - percent)) / 10000) * 100, 1);
