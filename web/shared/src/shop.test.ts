import { describe, expect, it } from "vitest";
import { missingShopFields, SHOP, waLink } from "./shop";

describe("shop", () => {
  it("menyebut kolom yang masih kosong", () => {
    expect(missingShopFields({ ...SHOP, email: "" })).toContain("email");
    expect(missingShopFields({ ...SHOP, email: "a@toko.id" })).not.toContain("email");
  });

  it("batas retur sama dengan RETURN_WINDOW_DAYS backend", () => expect(SHOP.returnDays).toBe(7));
});

describe("waLink", () => {
  it("menormalkan nomor dan meng-escape teks", () => {
    const want = "https://wa.me/628123456789?text=Halo%20%26%20hai";
    expect(waLink("Halo & hai", "0812-3456-789")).toBe(want);
    expect(waLink("Halo & hai", "+62 812-3456-789")).toBe(want);
    expect(waLink("x", "")).toBe("");
  });
});
