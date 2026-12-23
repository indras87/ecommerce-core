import type { ProductDetail } from "@core/shared";
import { colorLabel } from "./labels";

export interface Photo {
  url: string;
  /** Teks alternatif: nama produk dengan warna atau nomor foto. */
  alt: string;
}

/** Foto utama tiap warna lebih dulu, lalu galeri. Foto yang sama tidak diulang. */
export function productPhotos(p: Pick<ProductDetail, "name" | "images" | "photos">): Photo[] {
  const all = [
    ...Object.entries(p.images).map(([c, url]) => ({ url, alt: `${p.name}, ${colorLabel(c).toLowerCase()}` })),
    ...p.photos.map((url, i) => ({ url, alt: `${p.name}, foto ${i + 1}` })),
  ];
  return all.filter((x, i) => x.url && all.findIndex((y) => y.url === x.url) === i);
}
