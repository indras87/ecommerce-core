// Isi promosi yang tampil di store. API publik belum menyediakan daftar voucher,
// jadi samakan bagian ini dengan voucher aktif di admin.

/** Samakan dengan RETURN_WINDOW_DAYS di backend. */
export const RETURN_DAYS = 7;

export const MAIN_VOUCHER = { code: "HEMAT10", percent: "10%", title: "Potongan 10%", note: "maksimal Rp\u00a050.000" };

export const VOUCHERS = [
  MAIN_VOUCHER,
  { code: "POTONG25K", title: "Potongan Rp\u00a025.000", note: "belanja minimal Rp\u00a0100.000" },
  { code: "ONGKIRGRATIS", title: "Potongan ongkir", note: "hingga Rp\u00a020.000" },
];
