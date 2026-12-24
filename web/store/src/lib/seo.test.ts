import { describe, expect, it } from "vitest";
import type { ProductDetail } from "@core/shared";
import { canonical, clip, isPrivatePage, productJsonLd, robotsTxt, sitemapXml } from "./seo";

const product = (extra: Partial<ProductDetail> = {}) =>
  ({ id: 5, name: "Kaos", shortDescription: "Katun", description: "Adem", images: { black: "https://x.test/a.jpg" }, photos: [], minPrice: 100000, maxPrice: 120000, variants: [{ stock: 2 }], ...extra }) as unknown as ProductDetail;
const ld = (p: ProductDetail) => JSON.parse(productJsonLd(p, "https://toko.id"));

describe("seo", () => {
  it("clip memotong di batas kata", () => {
    expect(clip("pendek")).toBe("pendek");
    expect(clip("satu  dua\ntiga empat", 12)).toBe("satu dua…");
    expect(clip("a".repeat(200)).length).toBe(160);
  });

  it("canonical hanya menyimpan category dan page", () => {
    const u = new URL("http://lain.test/products?category=kaos&sort=oldest&page=2&utm=x");
    expect(canonical("https://toko.id/", u)).toBe("https://toko.id/products?category=kaos&page=2");
    expect(canonical("", u)).toBe("");
  });

  it("JSON-LD aman di dalam <script>", () => {
    expect(productJsonLd(product({ name: "</script><script>" }), "https://toko.id")).not.toContain("</script>");
  });

  it("rating hanya bila ada ulasan; stok habis bila semua varian kosong", () => {
    expect(ld(product()).aggregateRating).toBeUndefined();
    expect(ld(product({ reviews: { average: 4.5, count: 3 } as ProductDetail["reviews"] })).aggregateRating).toMatchObject({ ratingValue: 4.5, reviewCount: 3 });
    expect(ld(product()).offers.availability).toContain("InStock");
    expect(ld(product({ variants: [{ stock: 0 }] as ProductDetail["variants"] })).offers.availability).toContain("OutOfStock");
  });

  it("robots menolak semua kecuali di alamat resmi", () => {
    for (const site of ["", "http://localhost:4321", "https://localhost"]) expect(robotsTxt(site)).toContain("Disallow: /\n");
    expect(robotsTxt("https://toko.id/")).toContain("Sitemap: https://toko.id/sitemap.xml");
    expect(robotsTxt("https://toko.id")).not.toContain("Disallow");
  });

  it("sitemap meng-escape &", () => {
    expect(sitemapXml("https://toko.id", ["/products?a=1&b=2"])).toContain("<loc>https://toko.id/products?a=1&amp;b=2</loc>");
  });

  it("halaman pribadi dan hasil pencarian tidak diindeks", () => {
    const priv = (p: string) => isPrivatePage(new URL(`http://t.test${p}`));
    for (const p of ["/cart", "/checkout", "/orders/1", "/returns", "/wishlist", "/sign-in", "/sign-up", "/products?search=x"]) expect(priv(p)).toBe(true);
    for (const p of ["/", "/products", "/products/3", "/syarat"]) expect(priv(p)).toBe(false);
  });
});
