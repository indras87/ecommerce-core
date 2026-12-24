import { expect, it } from "vitest";
import { fromWibInput, salePrice, toWibInput } from "./sale";

it("waktu WIB bolak-balik dan harga promo dibulatkan ke Rp100", () => {
  expect(fromWibInput("2030-12-25T21:00")).toBe("2030-12-25T14:00:00.000Z");
  expect(toWibInput("2030-12-25T14:00:00Z")).toBe("2030-12-25T21:00");
  expect(fromWibInput("")).toBe("");
  expect([salePrice(119000, 20), salePrice(99999, 33), salePrice(50, 90)]).toEqual([95200, 66900, 1]);
});
