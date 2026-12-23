export interface Banner {
  id: number;
  slot: string;
  heading: string;
  label: string;
  title: string;
  body: string;
  imageUrl: string;
  image2Url: string;
  imageAlt: string;
  buttonLabel: string;
  linkUrl: string;
  button2Label: string;
  link2Url: string;
  product: { id: number; name: string; images: Record<string, string>; minPrice: number; maxPrice: number } | null;
  sortOrder: number;
  isActive: boolean;
}

export type BannerField = Exclude<keyof Banner, "id" | "slot" | "sortOrder" | "isActive" | "product"> | "productId";

export interface BannerSlot {
  slot: string;
  name: string;
  /** Letak di store, ditampilkan ke admin. */
  place: string;
  /** Jumlah banner aktif teratas yang ditampilkan store; sisanya cadangan. */
  show: number;
  /** Kolom yang dipakai slot ini beserta label formnya. */
  fields: Partial<Record<BannerField, string>>;
  /** Sama dengan daftar `required` di backend/internal/banner. */
  required: BannerField[];
}

const heading = "Judul bagian (cukup di banner pertama)";
const button = { buttonLabel: "Teks tombol", linkUrl: "Tautan tombol" };

export const BANNER_SLOTS: BannerSlot[] = [
  { slot: "announcement", name: "Bar atas", place: "Baris paling atas di semua halaman", show: 1, fields: { title: "Teks", linkUrl: "Tautan (boleh kosong)" }, required: ["title"] },
  { slot: "info", name: "Info", place: "Dua kotak di bawah header beranda", show: 2, fields: { title: "Judul", body: "Teks" }, required: ["title"] },
  {
    slot: "hero", name: "Banner utama", place: "Bagian pertama beranda", show: 1,
    fields: { title: "Judul", body: "Teks", imageUrl: "Gambar kiri", image2Url: "Gambar kanan (layar lebar)", ...button, button2Label: "Teks tombol kedua", link2Url: "Tautan tombol kedua" },
    required: ["title", "imageUrl"],
  },
  { slot: "voucher", name: "Voucher", place: "Strip voucher di beranda; yang pertama juga di halaman Produk", show: 3, fields: { label: "Kode voucher", title: "Judul", body: "Syarat" }, required: ["title", "label"] },
  {
    slot: "highlight", name: "Produk pilihan", place: "Banner kuning di beranda", show: 1,
    fields: { heading: "Judul bagian", title: "Judul", body: "Teks", imageUrl: "Gambar", imageAlt: "Keterangan gambar", productId: "Produk", ...button },
    required: ["title", "imageUrl"],
  },
  { slot: "discount", name: "Diskon", place: "Banner angka besar di beranda", show: 1, fields: { label: "Teks kecil", title: "Angka atau kata besar", body: "Syarat", imageUrl: "Gambar", ...button }, required: ["title"] },
  {
    slot: "weekend", name: "Tema", place: "Banner dengan kata besar di beranda", show: 1,
    fields: { heading: "Judul bagian", label: "Kata besar", title: "Judul", body: "Teks", imageUrl: "Gambar produk", image2Url: "Gambar suasana", productId: "Produk", ...button },
    required: ["title", "imageUrl", "image2Url"],
  },
  {
    slot: "arrival", name: "Baru masuk", place: "Di atas daftar produk terbaru", show: 1,
    fields: { heading: "Judul bagian", title: "Judul", body: "Teks", imageUrl: "Gambar kiri", image2Url: "Gambar kanan", ...button },
    required: ["title", "imageUrl", "image2Url"],
  },
  { slot: "complement", name: "Pelengkap", place: "Dua kartu besar di beranda", show: 2, fields: { heading, label: "Teks kecil", title: "Judul", imageUrl: "Gambar", productId: "Produk", linkUrl: "Tautan (bila tanpa produk)" }, required: ["title", "imageUrl"] },
  { slot: "gallery", name: "Galeri", place: "Slider foto di bagian bawah beranda; kartu produk mengikuti foto yang tampil", show: 6, fields: { heading, imageUrl: "Gambar", imageAlt: "Keterangan gambar", productId: "Produk (tampil sebagai kartu)" }, required: ["imageUrl", "imageAlt"] },
];
