import { BANNER_SLOTS, formatPriceRange, type Banner, type Page } from "@core/shared";
import { serverApi } from "./api";

export type Banners = Record<string, Banner[]>;

/** Kelompokkan per slot; tiap slot dibatasi jumlah yang ditampilkan store. */
export const groupBanners = (items: Banner[]): Banners =>
  Object.fromEntries(BANNER_SLOTS.map((s) => [s.slot, items.filter((b) => b.slot === s.slot).slice(0, s.show)]));

/** Banner aktif, diambil sekali per permintaan halaman. Bila API gagal, store tetap jalan tanpa banner. */
export function getBanners(locals: App.Locals): Promise<Banners> {
  return (locals.banners ??= serverApi<Page<Banner>>(locals, "/api/banners").then((p) => groupBanners(p.items), () => groupBanners([])));
}

export const bannerHref = (b: Banner) => (b.product ? `/products/${b.product.id}` : b.linkUrl);

/** Teks banner dengan harga produk dari database, bila ada. "Rp 20.000" tidak terpotong di ujung baris. */
export function bannerText(text: string, product?: Banner["product"]): string {
  const price = product ? formatPriceRange(product.minPrice, product.maxPrice) : "";
  return [text, price].filter(Boolean).join(", ").replace(/Rp (?=\d)/g, "Rp\u00a0");
}
