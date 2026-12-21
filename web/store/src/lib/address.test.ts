import { describe, expect, it } from "vitest";
import { validateAddress, type AddressInput } from "./address";

const ok: AddressInput = {
  recipientName: "Budi Santoso",
  phone: "081234567890",
  address: "Jl. Melati No. 5",
  district: "Coblong",
  city: "Bandung",
  province: "Jawa Barat",
  postalCode: "40132",
};

describe("validateAddress", () => {
  it("alamat valid tanpa error", () => {
    expect(validateAddress(ok)).toEqual({});
    expect(validateAddress({ ...ok, phone: "6281234567890" })).toEqual({});
  });

  it("telepon: terlalu pendek, +62, huruf, awalan salah", () => {
    for (const phone of ["12345", "+6281234567890", "08123abc789", "712345678901"]) {
      expect(Object.keys(validateAddress({ ...ok, phone }))).toEqual(["phone"]);
    }
  });

  it("kode pos harus tepat 5 digit", () => {
    for (const postalCode of ["4013", "401322", "4013a"]) {
      expect(Object.keys(validateAddress({ ...ok, postalCode }))).toEqual(["postalCode"]);
    }
  });

  it("batas panjang dihitung setelah trim dan per karakter", () => {
    expect(validateAddress({ ...ok, recipientName: " A " }).recipientName).toBeTruthy();
    expect(validateAddress({ ...ok, recipientName: "Zoë" })).toEqual({});
    expect(validateAddress({ ...ok, address: "x".repeat(256) }).address).toBeTruthy();
    expect(validateAddress({ ...ok, city: "a\u0000b" }).city).toBeTruthy();
  });
});
