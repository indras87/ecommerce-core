/** Identitas toko. Kolom kosong tidak ditampilkan; isi sebelum toko dibuka. */
export const SHOP = {
  name: "Toko",
  legalName: "",
  address: "",
  city: "",
  phone: "",
  email: "",
  whatsapp: "",
  hours: "",
  /** Samakan dengan RETURN_WINDOW_DAYS di backend. */
  returnDays: 7,
};

export type Shop = typeof SHOP;

export const missingShopFields = (shop: Shop = SHOP): string[] =>
  Object.entries(shop)
    .filter(([, v]) => v === "")
    .map(([k]) => k);
