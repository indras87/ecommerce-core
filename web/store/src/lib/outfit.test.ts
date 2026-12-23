import type { Category, ProductSummary } from "@core/shared";
import { expect, it } from "vitest";
import { outfitCategories, outfitPieces, outfitPrice } from "./outfit";

const cat = (slug: string) => ({ slug, name: slug }) as Category;
const prod = (minPrice: number | null, images: Record<string, string> = { black: "https://a/1.jpg" }) => ({ minPrice, images }) as ProductSummary;

it("urut dari kepala sampai kaki, kategori lain di belakang, maksimal 4", () => {
  const slugs = (s: string[]) => outfitCategories(s.map(cat)).map((c) => c.slug);
  expect(slugs(["jaket", "sepatu", "aksesoris", "celana", "kaos"])).toEqual(["aksesoris", "kaos", "celana", "sepatu"]);
  expect(slugs(["jaket", "sepatu", "kaos"])).toEqual(["kaos", "sepatu", "jaket"]);
});

it("kategori tanpa produk atau tanpa foto dilewati", () => {
  const pieces = outfitPieces([cat("kaos"), cat("celana"), cat("sepatu")], [prod(1), undefined, prod(2, {})]);
  expect(pieces.map((p) => p.category.slug)).toEqual(["kaos"]);
});

it("harga setelan adalah jumlah harga termurah", () => {
  const cats = [cat("kaos"), cat("celana")];
  expect(outfitPrice(outfitPieces(cats, [prod(99000), prod(179000)]))).toBe(278000);
  expect(outfitPrice(outfitPieces(cats, [prod(99000), prod(null)]))).toBeNull();
  expect(outfitPrice([])).toBeNull();
});
