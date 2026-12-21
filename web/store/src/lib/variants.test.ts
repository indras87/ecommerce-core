import { describe, expect, it } from "vitest";
import type { Variant } from "@core/shared";
import { colorsOf, findVariant, isSoldOut, priceLabel, sizesOf } from "./variants";

const v = (id: number, size: string, color: string, price: number, stock: number): Variant => ({ id, sku: `S${id}`, size, color, price, stock });
const variants = [v(1, "xl", "black", 119000, 0), v(2, "m", "black", 99000, 20), v(3, "m", "white", 99000, 3)];
const norm = (s: string) => s.replace(/\u00a0/g, " ");

describe("variants", () => {
  it("sizesOf berurutan sesuai daftar ukuran dan tanpa duplikat", () => {
    expect(sizesOf(variants)).toEqual(["m", "xl"]);
    expect(sizesOf([v(1, "42", "black", 1, 1), v(2, "s", "black", 1, 1)])).toEqual(["s", "42"]);
  });

  it("colorsOf unik", () => {
    expect(colorsOf(variants)).toEqual(["black", "white"]);
  });

  it("findVariant termasuk kombinasi yang tidak ada", () => {
    expect(findVariant(variants, "m", "white")?.id).toBe(3);
    expect(findVariant(variants, "xl", "white")).toBeUndefined();
    expect(findVariant(variants, null, "white")).toBeUndefined();
  });

  it("isSoldOut", () => {
    expect(isSoldOut(variants[0])).toBe(true);
    expect(isSoldOut(variants[1])).toBe(false);
    expect(isSoldOut(undefined)).toBe(true);
  });

  it("priceLabel: rentang tanpa pilihan, harga varian dengan pilihan", () => {
    expect(norm(priceLabel(variants))).toBe("Rp 99.000 – Rp 119.000");
    expect(norm(priceLabel(variants, variants[0]))).toBe("Rp 119.000");
    expect(norm(priceLabel([variants[1], variants[2]]))).toBe("Rp 99.000");
    expect(priceLabel([])).toBe("");
  });
});
