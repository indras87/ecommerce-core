// Gagal bila identitas toko belum lengkap; dipakai sebelum toko dibuka (make check-release).
import { missingShopFields } from "../src/shop.ts";

const missing = missingShopFields();
if (missing.length) {
  console.error(`SHOP di web/shared/src/shop.ts belum diisi: ${missing.join(", ")}`);
  process.exit(1);
}
console.log("Identitas toko lengkap.");
