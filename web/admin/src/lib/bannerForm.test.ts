import { BANNER_SLOTS } from "@core/shared";
import { describe, expect, it } from "vitest";
import { bannerStatus, emptyBanner, normalizeBanner, validateBanner } from "./bannerForm";

const hero = { ...emptyBanner("hero"), title: "Judul", imageUrl: "https://a.b/c.jpg", buttonLabel: "Belanja", linkUrl: "/products" };
const keys = (o: object) => Object.keys(o);

describe("validateBanner", () => {
  it("menerima banner yang benar", () => {
    expect(validateBanner(hero)).toEqual({});
    expect(validateBanner({ ...hero, linkUrl: "https://a.b" })).toEqual({});
    expect(validateBanner({ ...hero, linkUrl: "", productId: 3 })).toEqual({});
  });

  it("mewajibkan kolom sesuai slot", () => {
    for (const s of BANNER_SLOTS) expect(keys(validateBanner(emptyBanner(s.slot))).sort()).toEqual([...s.required].sort());
    expect(keys(validateBanner(emptyBanner("lain")))).toEqual(["slot"]);
  });

  it.each(["javascript:alert(1)", "//jahat.example", "/\\jahat.example", "http://a.b", "produk"])("menolak tautan %s", (linkUrl) => {
    expect(keys(validateBanner({ ...hero, linkUrl }))).toEqual(["linkUrl"]);
  });

  it("menolak gambar bukan https, tombol tanpa tautan, teks panjang, dan urutan salah", () => {
    expect(keys(validateBanner({ ...hero, imageUrl: "http://a.b/c.jpg" }))).toEqual(["imageUrl"]);
    expect(keys(validateBanner({ ...hero, linkUrl: "" }))).toEqual(["linkUrl"]);
    expect(keys(validateBanner({ ...hero, button2Label: "Lagi" }))).toEqual(["link2Url"]);
    expect(keys(validateBanner({ ...hero, title: "a".repeat(81) }))).toEqual(["title"]);
    expect(keys(validateBanner({ ...hero, sortOrder: -1 }))).toEqual(["sortOrder"]);
  });
});

it("normalizeBanner merapikan spasi dan mengosongkan kolom slot lain", () => {
  const b = normalizeBanner({ ...hero, slot: "info", title: " Info ", productId: 5 });
  expect(b).toMatchObject({ title: "Info", imageUrl: "", linkUrl: "", productId: null });
});

it("bannerStatus menandai cadangan dan nonaktif", () => {
  const items = [{ id: 1, isActive: true }, { id: 2, isActive: false }, { id: 3, isActive: true }, { id: 4, isActive: true }];
  expect(bannerStatus(items, 2)).toEqual({ 1: "Tampil", 2: "Nonaktif", 3: "Tampil", 4: "Cadangan" });
});
