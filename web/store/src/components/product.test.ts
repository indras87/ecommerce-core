// @vitest-environment happy-dom
import SizeGuide from "./SizeGuide.svelte";
import type { Banner, ProductDetail, ProductSummary } from "@core/shared";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { api, click, render, settle } from "../test/render";
import { addToCart, cart, inFlight } from "../stores/cart";
import EmptyCart from "./EmptyCart.svelte";
import LookSlider from "./LookSlider.svelte";
import PhotoZoom from "./PhotoZoom.svelte";
import ProductGallery from "./ProductGallery.svelte";
import VariantPicker from "./VariantPicker.svelte";

// fly dipasang ke mock supaya tes keranjang tidak bergantung pada animasi GSAP.
const fly = vi.hoisted(() => vi.fn(async (_: unknown) => {}));
vi.mock("../scripts/flyToCart", () => ({ flyToCart: fly }));

let seen: (on: boolean) => void = () => {};
const reduceMotion = (on: boolean) => vi.stubGlobal("matchMedia", (q: string) => ({ matches: on && q.includes("reduce"), addEventListener() {}, removeEventListener() {} }));

beforeEach(() => {
  cart.set([]);
  inFlight.set(0);
  fly.mockReset().mockResolvedValue(undefined);
  reduceMotion(false);
  vi.stubGlobal("IntersectionObserver", class {
    constructor(cb: (e: { isIntersecting: boolean }[]) => void) { seen = (on) => cb([{ isIntersecting: on }]); }
    observe() {}
    disconnect() {}
  });
});

const variant = (id: number, size: string, color: string, stock: number, price = 50000) => ({ id, sku: `S${id}`, size, color, stock, price });
const product = (extra = {}) => ({
  id: 3, name: "Kaos Polos", slug: "kaos", shortDescription: "Katun lembut", description: "Bahan katun.", categorySlug: "kaos", categoryName: "Kaos", weightGrams: 200, minPrice: 50000, maxPrice: 60000,
  images: { black: "https://img.test/hitam.jpg", white: "https://img.test/putih.jpg" }, photos: ["https://img.test/detail.jpg"],
  variants: [variant(1, "m", "black", 10), variant(2, "l", "black", 0), variant(3, "m", "white", 2, 60000)],
  ...extra,
}) as unknown as ProductDetail;

describe("VariantPicker", () => {
  it("sebelum memilih: rentang harga dan tombol keranjang mati", () => {
    const s = render(VariantPicker, { product: product() });
    expect(s.text()).toContain("Rp 50.000 - Rp 60.000".replace(" - ", s.text().includes("–") ? " – " : " - "));
    expect(s.text()).toContain("Pilih warna dan ukuran");
    expect(s.button("Tambah ke keranjang").disabled).toBe(true);
  });

  it("memilih warna dan ukuran: harga, stok, dan kombinasi habis dimatikan", async () => {
    const onColor = vi.fn();
    const s = render(VariantPicker, { product: product(), onColor });
    expect(s.button("L, habis").disabled, "habis tetap bisa dipilih").toBe(false);
    await click(s.button("Hitam"));
    expect(onColor).toHaveBeenCalledWith("black");
    await click(s.button("M"));
    expect(s.text()).toContain("Stok 10");
    await click(s.button("Putih"));
    expect(s.text()).toContain("Tinggal 2");
    expect(s.text()).toContain("Rp 60.000");
    expect(s.button("Putih").getAttribute("aria-pressed")).toBe("true");
  });

  it("jumlah dibatasi stok dan kembali ke 1 saat varian diganti", async () => {
    const s = render(VariantPicker, { product: product() });
    await click(s.button("Putih"));
    await click(s.button("M"));
    await click(s.button("Tambah jumlah"));
    expect(s.field("jumlah").value).toBe("2");
    expect(s.button("Tambah jumlah").disabled).toBe(true);
    await click(s.button("Hitam"));
    expect(s.field("jumlah").value).toBe("1");
  });

  it("menambah ke keranjang dengan data varian, foto warna itu, dan pemberitahuan sementara", async () => {
    vi.useFakeTimers();
    const s = render(VariantPicker, { product: product() });
    await click(s.button("Putih"));
    await click(s.button("M"));
    await click(s.button("Tambah ke keranjang"));
    expect(cart.get()).toEqual([{ variantId: 3, quantity: 1, name: "Kaos Polos", sku: "S3", size: "m", color: "white", image: "https://img.test/putih.jpg", price: 60000 }]);
    expect(s.text()).toContain("Ditambahkan ke keranjang.");
    expect(s.link("Lihat keranjang").getAttribute("href")).toBe("/cart");
    expect(fly.mock.calls[0][0]).toMatchObject({ gained: 1 });
    await vi.advanceTimersByTimeAsync(2500);
    await settle();
    expect(s.text()).not.toContain("Ditambahkan ke keranjang.");
  });

  it("keranjang sudah penuh sesuai stok: tidak bertambah dan tidak ada animasi", async () => {
    addToCart({ variantId: 3, quantity: 2, name: "x", sku: "x", size: "m", color: "white", image: "", price: 60000 });
    const s = render(VariantPicker, { product: product() });
    await click(s.button("Putih"));
    await click(s.button("M"));
    await click(s.button("Tambah ke keranjang"));
    expect(cart.get()[0].quantity).toBe(2);
    expect(fly).not.toHaveBeenCalled();
    expect(inFlight.get()).toBe(0);
  });

  it("animasi gagal: barang tetap masuk dan penghitung kembali normal", async () => {
    fly.mockRejectedValue(new Error("gsap"));
    const s = render(VariantPicker, { product: product() });
    await click(s.button("Hitam"));
    await click(s.button("M"));
    await click(s.button("Tambah ke keranjang"));
    expect(cart.get().length).toBe(1);
    expect(inFlight.get()).toBe(0);
  });

  it("varian habis: tombol keranjang berganti Kabari saya, lalu menyebut email tujuan", async () => {
    vi.stubGlobal("Clerk", { load: async () => {}, session: { getToken: async () => "token-uji" }, user: { primaryEmailAddress: { emailAddress: "rani@x.id" } } });
    const net = api({ "POST /api/stock-alerts": undefined });
    const s = render(VariantPicker, { product: product() });
    await click(s.button("Hitam"));
    await click(s.button("L, habis"));
    expect(s.buttons("Tambah ke keranjang")).toHaveLength(0);
    await click(s.button("Kabari saya"));
    expect(net.calls[0].body).toEqual({ variantId: 2 });
    expect(s.text()).toContain("Kami akan mengirim email ke rani@x.id");
    expect(s.button("Kabari saya").disabled).toBe(true);
  });

  it("produk tanpa varian: tidak ada yang bisa dibeli", () => {
    const s = render(VariantPicker, { product: product({ variants: [] }) });
    expect(s.button("Tambah ke keranjang").disabled).toBe(true);
  });
});

describe("ProductGallery", () => {
  const main = () => document.querySelector<HTMLImageElement>("[data-product-photo] img")!;

  it("menampilkan foto warna lalu galeri; memilih warna mengganti foto utama", async () => {
    const s = render(ProductGallery, { product: product() });
    expect(s.buttons(/^Kaos Polos, /).length).toBe(3);
    expect(main().src).toContain("hitam");
    await click(s.button("Kaos Polos, foto 1"));
    expect(main().src).toContain("detail");
    await click(s.button("Putih"));
    expect(main().src).toContain("putih");
    expect(s.button("Kaos Polos, putih").getAttribute("aria-pressed")).toBe("true");
  });

  it("satu foto: tanpa deretan kecil; deskripsi kosong disembunyikan", () => {
    const s = render(ProductGallery, { product: product({ images: { black: "https://img.test/a.jpg" }, photos: [], description: "" }) });
    expect(document.querySelector("[aria-label='Pilih foto']")).toBeNull();
    expect(s.text()).not.toContain("Deskripsi");
    expect(s.text()).toContain("Bisa diajukan sampai 7 hari");
  });

  it("warna tanpa foto: foto yang tampil dipertahankan", async () => {
    const s = render(ProductGallery, { product: product({ images: { black: "https://img.test/hitam.jpg" } }) });
    await click(s.button("Putih"));
    expect(main().src).toContain("hitam");
  });
});

describe("PhotoZoom", () => {
  const photos = [1, 2, 3].map((i) => ({ url: `https://img.test/${i}.jpg`, alt: `foto ${i}` }));
  const key = (k: string) => document.querySelector("dialog")!.dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true }));

  it("layar penuh: buka, geser berputar dengan tombol dan panah, lalu tutup", async () => {
    const s = render(PhotoZoom, { photos });
    await click(s.button("Perbesar foto foto 1"));
    expect(document.querySelector("dialog")!.open).toBe(true);
    expect(s.text()).toContain("1 dari 3");
    await click(s.button("Foto sebelumnya"));
    expect(s.text()).toContain("3 dari 3");
    key("ArrowRight");
    await settle();
    expect(s.text()).toContain("1 dari 3");
    key("ArrowLeft");
    await settle();
    expect(s.text()).toContain("3 dari 3");
    await click(s.button("Tutup"));
    expect(document.querySelector("dialog")!.open).toBe(false);
  });

  it("diperbesar: panah tidak mengganti foto sampai dikecilkan lagi", async () => {
    const s = render(PhotoZoom, { photos });
    await click(s.button("Perbesar foto foto 1"));
    await click(s.button("Perbesar foto"));
    expect(s.buttons("Foto berikutnya")).toEqual([]);
    key("ArrowRight");
    await settle();
    expect(s.text()).toContain("1 dari 3");
    await click(s.button("Kecilkan foto"));
    await click(s.button("Foto berikutnya"));
    expect(s.text()).toContain("2 dari 3");
  });

  it("kaca pembesar hanya untuk mouse", async () => {
    render(PhotoZoom, { photos });
    const b = document.querySelector("[data-product-photo]")!;
    const move = async (pointerType: string) => { b.dispatchEvent(new PointerEvent("pointermove", { pointerType, clientX: 5, clientY: 5, bubbles: true })); await settle(); };
    await move("touch");
    expect(b.querySelectorAll("img").length).toBe(1);
    await move("mouse");
    expect(b.querySelectorAll("img").length).toBe(2);
    b.dispatchEvent(new PointerEvent("pointerleave"));
    await settle();
    expect(b.querySelectorAll("img").length).toBe(1);
  });

  it("tanpa foto: tidak ada tombol perbesar", () => {
    render(PhotoZoom, { photos: [] });
    expect(document.querySelector("[data-product-photo]")).toBeNull();
  });
});

describe("LookSlider", () => {
  const look = (id: number) => ({ id, slot: "gallery", imageUrl: `https://img.test/look${id}.jpg`, imageAlt: `Gaya ${id}`, product: { id: id * 10, name: `Produk ${id}`, images: { black: `https://img.test/p${id}.jpg` }, minPrice: 1000, maxPrice: 1000 } }) as unknown as Banner;
  const looks = [look(1), look(2), look(3)];
  const active = () => document.querySelector("[aria-current=true]")!.getAttribute("aria-label");

  it("berjalan sendiri tiap 4 detik selama terlihat, dan berhenti saat di luar layar", async () => {
    vi.useFakeTimers();
    render(LookSlider, { looks, label: "Galeri" });
    await vi.advanceTimersByTimeAsync(9000);
    expect(active(), "belum terlihat").toBe("Foto 1: Gaya 1");
    seen(true);
    await settle();
    await vi.advanceTimersByTimeAsync(4000);
    await settle();
    expect(active()).toBe("Foto 2: Gaya 2");
    expect(document.body.textContent).toContain("Produk 2");
    seen(false);
    await settle();
    await vi.advanceTimersByTimeAsync(20000);
    expect(active()).toBe("Foto 2: Gaya 2");
  });

  it("titik memilih foto lewat jalan terpendek", async () => {
    vi.useFakeTimers();
    const s = render(LookSlider, { looks, label: "Galeri" });
    await click(s.button("Foto 3: Gaya 3"));
    expect(active()).toBe("Foto 3: Gaya 3");
    await vi.advanceTimersByTimeAsync(1000);
    expect(active()).toBe("Foto 3: Gaya 3");
  });

  it("geser dengan jari; sentuhan pendek diabaikan", async () => {
    render(LookSlider, { looks, label: "Galeri" });
    const strip = document.querySelector(".penuh")!;
    const swipe = async (from: number, to: number) => {
      strip.dispatchEvent(new PointerEvent("pointerdown", { clientX: from, bubbles: true }));
      strip.dispatchEvent(new PointerEvent("pointerup", { clientX: to, bubbles: true }));
      await settle();
    };
    await swipe(100, 80);
    expect(active()).toBe("Foto 1: Gaya 1");
    await swipe(200, 100);
    expect(active()).toBe("Foto 2: Gaya 2");
    await swipe(100, 200);
    expect(active()).toBe("Foto 1: Gaya 1");
  });

  it("satu foto saja: tanpa titik", () => {
    render(LookSlider, { looks: [look(1)], label: "Galeri" });
    expect(document.querySelectorAll("button").length).toBe(0);
    expect(document.body.textContent).toContain("Produk 1");
  });
});

describe("EmptyCart", () => {
  const item = (id: number, min: number | null, max = min) => ({ id, name: `Produk ${id}`, images: { black: "https://img.test/a.jpg" }, minPrice: min, maxPrice: max }) as unknown as ProductSummary;

  it("gerak dikurangi: setiap produk tampil sekali dan diam", () => {
    reduceMotion(true);
    const s = render(EmptyCart, { products: [item(1, 1000), item(2, 1000, 2000), item(3, null)] });
    expect(document.querySelectorAll("li").length).toBe(3);
    expect(s.text()).toContain("Produk 1 Rp 1.000");
    expect(s.text()).toContain("Produk 2 Mulai Rp 1.000");
  });

  it("bergerak: salinan untuk putaran tidak terbaca pembaca layar dan tidak bisa difokus", async () => {
    render(EmptyCart, { products: [item(1, 1000), item(2, 1000)] });
    await settle();
    const list = [...document.querySelectorAll("li")];
    expect(list.length).toBe(16);
    expect(list.filter((l) => l.getAttribute("aria-hidden") !== "true").length).toBe(2);
    expect(list.filter((l) => l.querySelector("a")!.tabIndex !== -1).length).toBe(2);
  });
});

describe("SizeGuide", () => {
  it("hanya tampil bila ada panduan; dialog bisa dibuka dan ditutup", async () => {
    expect(render(SizeGuide, { text: "" }).buttons("Panduan ukuran")).toHaveLength(0);
    const s = render(SizeGuide, { text: "Ukuran;Dada\nM;100" });
    await click(s.button("Panduan ukuran"));
    const d = document.querySelector("dialog")!;
    expect(d.open).toBe(true);
    expect(d.textContent).toContain("100");
    await click(s.button("Tutup"));
    expect(d.open).toBe(false);
  });
});

describe("VariantPicker: promo", () => {
  it("harga semula dicoret dan batas promo disebut; tanpa promo tidak ada", async () => {
    const sale = { percent: 20, startsAt: "2030-01-01T00:00:00Z", endsAt: "2030-12-25T14:00:00Z" };
    const p = product({ sale, compareAtMin: 50000, compareAtMax: 60000, variants: [{ ...variant(1, "m", "black", 10), price: 40000, compareAtPrice: 50000 }] });
    const s = render(VariantPicker, { product: p });
    expect(s.text()).toContain("-20%");
    expect(document.querySelector("s")!.textContent).toContain("60.000");
    await click(s.button("Hitam"));
    await click(s.button("M"));
    expect(document.querySelector("s")!.textContent).not.toContain("60.000");
    expect(s.text()).toContain("Promo sampai");
    document.body.innerHTML = "";
    expect(render(VariantPicker, { product: product() }).text()).not.toContain("Promo sampai");
  });
});
