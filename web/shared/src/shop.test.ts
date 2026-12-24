import { describe, expect, it } from "vitest";
import { missingShopFields, SHOP } from "./shop";

describe("shop", () => {
  it("menyebut kolom yang masih kosong", () => {
    expect(missingShopFields({ ...SHOP, email: "" })).toContain("email");
    expect(missingShopFields({ ...SHOP, email: "a@toko.id" })).not.toContain("email");
  });

  it("batas retur sama dengan RETURN_WINDOW_DAYS backend", () => expect(SHOP.returnDays).toBe(7));
});
