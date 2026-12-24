// @vitest-environment happy-dom
import { MAX_REVIEW_BODY, type OwnReview, type ProductReview, type ReviewSummary } from "@core/shared";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { api, chooseFiles, click, deferred, fail, fill, image, render, settle } from "../test/render";
import ProductReviews from "./ProductReviews.svelte";
import ReviewForm from "./ReviewForm.svelte";
import Stars from "./Stars.svelte";

const item = (id: number, name: string, review: OwnReview | null = null, productId: number | null = id * 10) => ({ id, productId, name, size: "m", color: "black", image: "", review });
const own = (extra: Partial<OwnReview> = {}): OwnReview => ({ rating: 4, body: "Adem", photoUrls: [], hidden: false, ...extra });
const PUT = "PUT /api/orders/7/reviews";
const form = (items = [item(1, "Kaos"), item(2, "Topi")], extra = {}) => render(ReviewForm, { orderId: 7, items, reviewerName: "Rani P.", ...extra });
const star = (itemId: number, n: number) => click(document.querySelector<HTMLInputElement>(`input[name="bintang-${itemId}"][value="${n}"]`)!);
const story = (itemId: number) => document.querySelector<HTMLTextAreaElement>(`#cerita-${itemId}`)!;

beforeEach(() => vi.stubGlobal("scrollTo", vi.fn()));

describe("Stars", () => {
  it("membulatkan ke bintang penuh dan membacakan angka aslinya", () => {
    render(Stars, { rating: 3.6 });
    expect(document.querySelector("[role=img]")!.getAttribute("aria-label")).toBe("3,6 dari 5 bintang");
    expect(document.querySelectorAll(".fill-kunyit-400")).toHaveLength(4);
  });
});

describe("ReviewForm", () => {
  it("belum ada bintang: tidak bisa dikirim, cerita dan foto belum muncul", async () => {
    const fake = api({});
    const s = form();
    expect(s.button("Kirim ulasan").disabled).toBe(true);
    expect(s.text()).toContain("Beri bintang minimal untuk satu barang.");
    expect(story(1)).toBeNull();
    document.querySelector("form")!.dispatchEvent(new Event("submit", { cancelable: true }));
    await settle();
    expect(fake.calls).toEqual([]);
  });

  it("bintang dari tautan pesanan sudah terisi", () => {
    const s = form(undefined, { preset: { item: 2, rating: 4 } });
    expect(s.button("Kirim ulasan").disabled).toBe(false);
    expect(document.querySelector<HTMLInputElement>('input[name="bintang-2"][value="4"]')!.checked).toBe(true);
  });

  it("hanya barang berbintang yang dikirim, cerita dirapikan, lalu ucapan terima kasih", async () => {
    const fake = api({ [PUT]: {} });
    const s = form();
    await star(1, 5);
    fill(story(1), "  Pas di badan \n");
    await settle();
    await click(s.button("Kirim ulasan"));
    expect(fake.calls).toEqual([{ method: "PUT", path: "/api/orders/7/reviews", token: "Bearer token-uji", body: { items: [{ orderItemId: 1, rating: 5, body: "Pas di badan", photoUrls: [] }] } }]);
    expect(s.text()).toContain("Terima kasih, Rani");
    expect(s.text()).toContain("Topi masih bisa diulas dari halaman pesanan.");
    expect(s.link("Lihat di halaman produk").getAttribute("href")).toBe("/products/10#ulasan");
  });

  it("beberapa barang dikirim sekaligus", async () => {
    const fake = api({ [PUT]: {} });
    const s = form();
    await star(1, 5);
    await star(2, 2);
    await click(s.button("Kirim 2 ulasan"));
    expect(fake.calls[0].body.items.map((i: { rating: number }) => i.rating)).toEqual([5, 2]);
  });

  it("mengubah ulasan: tombol baru aktif setelah ada perubahan", async () => {
    const fake = api({ [PUT]: {} });
    const s = form([item(1, "Kaos", own())]);
    expect(s.button("Kirim ulasan").disabled).toBe(true);
    fill(story(1), "Adem ");
    await settle();
    expect(s.button("Kirim ulasan").disabled).toBe(true);
    fill(story(1), "Adem sekali");
    await settle();
    await click(s.button("Simpan perubahan"));
    expect(fake.calls[0].body.items[0]).toMatchObject({ rating: 4, body: "Adem sekali" });
  });

  it("ulasan yang disembunyikan diberi tahu dan tidak dijanjikan tampil", async () => {
    api({ [PUT]: {} });
    const s = form([item(1, "Kaos", own({ hidden: true }))]);
    expect(s.text()).toContain("Disembunyikan toko.");
    await star(1, 5);
    await click(s.button("Simpan perubahan"));
    expect(s.text()).toContain("Ulasan Anda sudah tersimpan.");
    expect(s.text()).not.toContain("Lihat di halaman produk");
  });

  it("ulasan untuk produk yang sudah dihapus tetap bisa diubah, tanpa tautan", async () => {
    api({ [PUT]: {} });
    const s = form([item(1, "Kaos", own(), null)]);
    await star(1, 3);
    await click(s.button("Simpan perubahan"));
    expect(s.text()).toContain("Ulasan Anda sudah tersimpan.");
  });

  it.each([
    ["ditolak server", () => fail(409, "conflict", "Pesanan ini belum bisa diulas."), "Pesanan ini belum bisa diulas."],
    ["koneksi putus", () => { throw new TypeError("network"); }, "Ulasan belum terkirim. Periksa koneksi Anda"],
  ])("%s: pesan tampil dan isian tetap ada", async (_, reply, want) => {
    api({ [PUT]: reply });
    const s = form();
    await star(1, 5);
    fill(story(1), "Jangan hilang");
    await settle();
    await click(s.button("Kirim ulasan"));
    expect(s.alert()).toContain(want);
    expect(story(1).value).toBe("Jangan hilang");
    expect(s.button("Kirim ulasan").disabled).toBe(false);
  });

  it("klik dua kali hanya mengirim sekali", async () => {
    const wait = deferred<object>();
    const fake = api({ [PUT]: () => wait.promise });
    const s = form();
    await star(1, 5);
    const b = s.button("Kirim ulasan");
    await click(b);
    expect(s.button("Mengirim…").disabled).toBe(true);
    await click(b);
    wait.resolve({});
    await settle();
    expect(fake.calls).toHaveLength(1);
  });

  it("menunggu foto selesai diunggah", async () => {
    const wait = deferred<object>();
    vi.stubEnv("PUBLIC_CLOUDINARY_CLOUD_NAME", "demo");
    vi.stubEnv("PUBLIC_CLOUDINARY_UPLOAD_PRESET", "uji");
    const fake = api({ [PUT]: {}, "POST /v1_1/demo/image/upload": () => wait.promise });
    const s = form();
    await star(1, 5);
    chooseFiles(document.querySelector("input[type=file]")!, image("a.jpg"));
    await settle();
    expect(s.button("Kirim ulasan").disabled).toBe(true);
    expect(s.text()).toContain("Tunggu sampai foto selesai diunggah.");
    wait.resolve({ secure_url: "https://res.cloudinary.com/demo/image/upload/a.jpg" });
    await settle();
    await click(s.button("Kirim ulasan"));
    expect(fake.calls.at(-1)!.body.items[0].photoUrls).toEqual(["https://res.cloudinary.com/demo/image/upload/a.jpg"]);
    vi.unstubAllEnvs();
  });

  it("cerita dibatasi sesuai batas server", async () => {
    form();
    await star(1, 5);
    expect(story(1).getAttribute("maxlength")).toBe(String(MAX_REVIEW_BODY));
  });
});

describe("ProductReviews", () => {
  const LIST = "GET /api/products/5/reviews";
  const review = (id: number, extra: Partial<ProductReview> = {}): ProductReview => ({ id, author: `Pembeli ${id}`, rating: 5, body: `Isi ${id}`, photoUrls: [], size: "m", color: "black", reply: "", createdAt: "2026-12-20T03:00:00Z", ...extra });
  const summary = (extra: Partial<ReviewSummary> = {}): ReviewSummary => ({ average: 4.6, count: 5, stars: [0, 0, 1, 0, 4], photos: [], photoCount: 0, ...extra });
  const list = (extra = {}) => render(ProductReviews, { productId: 5, summary: summary(), initial: { items: [review(1), review(2)], total: 5 }, pageSize: 2, ...extra });
  const shown = () => [...document.querySelectorAll("#ulasan ul[aria-busy] > li")].map((li) => li.textContent!.match(/Pembeli \d+/)![0]);

  it("belum ada ulasan", () => {
    const s = list({ summary: summary({ count: 0, average: 0, stars: [0, 0, 0, 0, 0] }), initial: { items: [], total: 0 } });
    expect(s.text()).toContain("Belum ada ulasan");
    expect(s.buttons("Semua")).toHaveLength(0);
  });

  it("rata-rata, jumlah tiap bintang, isi, dan balasan toko", () => {
    const s = list({ initial: { items: [review(1, { reply: "Terima kasih" })], total: 1 } });
    expect(s.text()).toContain("4,6 dari 5, menurut 5 pembeli");
    expect([...document.querySelectorAll("dl dd")].map((d) => d.textContent!.trim())).toEqual(["4", "0", "1", "0", "0"]);
    expect(s.text()).toMatch(/Pembeli 1 membeli M, Hitam Balasan toko Terima kasih/);
  });

  it("muat lagi menambah tanpa menggandakan ulasan yang bergeser", async () => {
    const fake = api({ [LIST]: { items: [review(2), review(3)], total: 6 } });
    const s = list();
    await click(s.button("Muat 2 ulasan lagi"));
    expect(fake.calls[0].path).toBe("/api/products/5/reviews?filter=&limit=2&offset=2");
    expect(shown()).toEqual(["Pembeli 1", "Pembeli 2", "Pembeli 3"]);
  });

  it("gagal muat lagi: daftar tetap ada dan Coba lagi melanjutkan", async () => {
    const fake = api({ [LIST]: () => fail(500, "internal", "Server sibuk") });
    const s = list();
    await click(s.button("Muat 2 ulasan lagi"));
    expect(s.alert()).toContain("Server sibuk");
    expect(shown()).toHaveLength(2);
    fake.routes[LIST] = { items: [review(3)], total: 3 };
    await click(s.button("Coba lagi"));
    expect(shown()).toEqual(["Pembeli 1", "Pembeli 2", "Pembeli 3"]);
    expect(s.alert()).toBe("");
  });

  it("saringan memuat dari awal, kosong diberi tahu", async () => {
    const fake = api({ [LIST]: { items: [], total: 0 } });
    const s = list();
    await click(s.button("Bintang 1–3"));
    expect(fake.calls[0].path).toBe("/api/products/5/reviews?filter=low&limit=2&offset=0");
    expect(s.button("Bintang 1–3").getAttribute("aria-pressed")).toBe("true");
    expect(s.text()).toContain("Tidak ada ulasan untuk saringan ini.");
  });

  it("jawaban saringan lama yang terlambat diabaikan", async () => {
    const slow = deferred<object>();
    api({ [LIST]: (_: unknown, url: URL) => (url.searchParams.get("filter") === "low" ? slow.promise : { items: [review(8)], total: 1 }) });
    const s = list();
    await click(s.button("Bintang 1–3"));
    await click(s.button("Bintang 4–5"));
    slow.resolve({ items: [review(9)], total: 1 });
    await settle();
    expect(shown()).toEqual(["Pembeli 8"]);
  });

  it("gagal dimuat di server: bisa dicoba lagi", async () => {
    api({ [LIST]: { items: [review(1)], total: 1 } });
    const s = list({ initial: null });
    expect(s.alert()).toContain("Gagal memuat ulasan.");
    await click(s.button("Coba lagi"));
    expect(shown()).toEqual(["Pembeli 1"]);
  });

  it("foto bisa diperbesar; sisa foto membuka saringan foto", async () => {
    const fake = api({ [LIST]: { items: [review(1)], total: 1 } });
    const s = list({ summary: summary({ photos: ["https://x.test/a.jpg", "https://x.test/b.jpg"], photoCount: 6 }) });
    await click(s.button("Perbesar foto pembeli 2"));
    const dialog = document.querySelector("dialog")!;
    expect(dialog.open).toBe(true);
    expect(dialog.querySelector("img")!.getAttribute("src")).toContain("b.jpg");
    await click(s.button("Tutup"));
    expect(dialog.open).toBe(false);
    await click(s.button(/foto lagi/));
    expect(fake.calls[0].path).toContain("filter=photos");
  });
});
