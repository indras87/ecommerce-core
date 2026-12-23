import { describe, expect, it } from "vitest";
import { applySamePrice, buildMatrix, defaultSku, movePhoto, validateProduct, type ProductInput, type VariantRow } from "./variantMatrix";

const row = (size: string, color: string, o: Partial<VariantRow> = {}): VariantRow => ({ size, color, sku: `K-${size}-${color}`, price: 99000, stock: 5, ...o });
const ok: ProductInput = {
  name: "Kaos Polos",
  shortDescription: "Kaos katun",
  description: "Kaos katun 30s",
  categorySlug: "kaos",
  weightGrams: 200,
  images: { black: "https://res.cloudinary.com/demo/a.jpg" },
  photos: [],
  variants: [row("m", "black")],
};

describe("buildMatrix", () => {
  it("satu baris per kombinasi dengan SKU bawaan huruf besar", () => {
    const m = buildMatrix(["m", "xl"], ["black", "white"], [], "kp");
    expect(m.map((r) => r.sku)).toEqual(["KP-M-BLACK", "KP-M-WHITE", "KP-XL-BLACK", "KP-XL-WHITE"]);
    expect(m.every((r) => r.price === 0 && r.stock === 0)).toBe(true);
  });

  it("baris yang sudah ada dipertahankan, kombinasi yang dilepas hilang", () => {
    const keep = row("m", "black", { id: 7, price: 111 });
    const m = buildMatrix(["m"], ["black", "white"], [keep, row("xl", "black")], "KP");
    expect(m[0]).toBe(keep);
    expect(m).toHaveLength(2);
  });

  it("SKU bawaan membuang karakter yang ditolak backend", () => {
    expect(defaultSku("Kaos Polos!", "m", "black")).toBe("KAOSPOLOS-M-BLACK");
  });
});

describe("applySamePrice", () => {
  it("mengisi semua baris tanpa mengubah yang lain", () => {
    const r = applySamePrice([row("m", "black"), row("l", "black", { stock: 9 })], 50000);
    expect(r.map((x) => x.price)).toEqual([50000, 50000]);
    expect(r[1].stock).toBe(9);
  });
});

describe("validateProduct", () => {
  it("input valid tanpa error", () => {
    expect(validateProduct(ok)).toEqual({});
  });

  it("field dasar", () => {
    const e = validateProduct({ ...ok, name: " ", shortDescription: "x".repeat(61), description: "", categorySlug: "", weightGrams: 0 });
    expect(Object.keys(e).sort()).toEqual(["categorySlug", "description", "name", "shortDescription", "weightGrams"]);
    expect(validateProduct({ ...ok, weightGrams: 100001 }).weightGrams).toBeTruthy();
  });

  it("galeri maksimal 10 foto", () => {
    const photos = Array.from({ length: 11 }, (_, i) => `https://a.b/${i}.jpg`);
    expect(validateProduct({ ...ok, photos: photos.slice(1) })).toEqual({});
    expect(Object.keys(validateProduct({ ...ok, photos }))).toEqual(["photos"]);
  });

  it("harga, stok dan SKU per varian", () => {
    const e = validateProduct({ ...ok, variants: [row("m", "black", { price: 0, stock: -1, sku: "a b" })] });
    expect(Object.keys(e).sort()).toEqual(["variant:m:black:price", "variant:m:black:sku", "variant:m:black:stock"]);
    expect(validateProduct({ ...ok, variants: [row("m", "black", { price: 100000001 })] })["variant:m:black:price"]).toBeTruthy();
    expect(validateProduct({ ...ok, variants: [row("m", "black", { stock: 100001 })] })["variant:m:black:stock"]).toBeTruthy();
  });

  it("SKU ganda, tanpa varian, dan warna tanpa gambar", () => {
    expect(validateProduct({ ...ok, variants: [row("m", "black", { sku: "A" }), row("l", "black", { sku: "A" })] })["variant:l:black:sku"]).toBe("SKU ganda");
    expect(validateProduct({ ...ok, variants: [] }).variants).toBeTruthy();
    expect(validateProduct({ ...ok, variants: [row("m", "white")] })["image:white"]).toBeTruthy();
    expect(validateProduct({ ...ok, images: { black: "http://x/a.jpg" } })["image:black"]).toBeTruthy();
  });
});

it("movePhoto menukar urutan dan berhenti di ujung", () => {
  const p = ["a", "b", "c"];
  expect(movePhoto(p, 0, 1)).toEqual(["b", "a", "c"]);
  expect(movePhoto(p, 2, -1)).toEqual(["a", "c", "b"]);
  expect(movePhoto(p, 0, -1)).toBe(p);
  expect(movePhoto(p, 2, 1)).toBe(p);
});
