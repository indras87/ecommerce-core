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

/** Tautan chat WhatsApp; kosong bila nomor belum diisi. Awalan 0 menjadi 62. */
export const waLink = (text: string, number: string = SHOP.whatsapp): string => {
  const digits = number.replace(/\D/g, "").replace(/^0/, "62");
  return digits ? `https://wa.me/${digits}?text=${encodeURIComponent(text)}` : "";
};
