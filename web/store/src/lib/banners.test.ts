import type { Banner } from "@core/shared";
import { expect, it } from "vitest";
import { bannerHref, bannerText, groupBanners } from "./banners";

const banner = (o: Partial<Banner>): Banner => ({
  id: 1, slot: "info", heading: "", label: "", title: "", body: "", imageUrl: "", image2Url: "", imageAlt: "", buttonLabel: "", linkUrl: "",
  button2Label: "", link2Url: "", product: null, sortOrder: 0, isActive: true, ...o,
});
const product = { id: 7, name: "Kaos", images: {}, minPrice: 99000, maxPrice: 119000 };

it("groupBanners membatasi jumlah per slot dan mengabaikan slot asing", () => {
  const g = groupBanners([1, 2, 3].map((id) => banner({ id })).concat(banner({ id: 4, slot: "lain" })));
  expect(g.info.map((b) => b.id)).toEqual([1, 2]);
  expect(g.hero).toEqual([]);
  expect(g.lain).toBeUndefined();
});

it("bannerHref mengutamakan produk", () => {
  expect(bannerHref(banner({ linkUrl: "/products", product }))).toBe("/products/7");
  expect(bannerHref(banner({ linkUrl: "/products" }))).toBe("/products");
  expect(bannerHref(banner({}))).toBe("");
});

it("bannerText menambahkan harga produk", () => {
  expect(bannerText("Tahan cuci", product).replaceAll("\u00a0", " ")).toBe("Tahan cuci, Rp 99.000 – Rp 119.000");
  expect(bannerText("maksimal Rp 50.000")).toBe("maksimal Rp\u00a050.000");
  expect(bannerText("")).toBe("");
});
