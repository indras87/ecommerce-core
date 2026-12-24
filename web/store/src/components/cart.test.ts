// @vitest-environment happy-dom
import { beforeEach, describe, expect, it, vi } from "vitest";
import { api, click, deferred, fail, fill, page, render, settle } from "../test/render";
import { cart, inFlight, type CartLine } from "../stores/cart";
import CartBadge from "./CartBadge.svelte";
import CartView from "./CartView.svelte";
import Stepper from "./Stepper.svelte";

vi.stubGlobal("matchMedia", () => ({ matches: true, addEventListener() {}, removeEventListener() {} }));
const line = (variantId: number, extra: Partial<CartLine> = {}): CartLine => ({ variantId, quantity: 1, name: `Barang ${variantId}`, sku: `S${variantId}`, size: "m", color: "black", image: "", price: 10000, ...extra });
const ok = (l: CartLine, extra = {}) => ({ variantId: l.variantId, found: true, available: true, stock: 10, price: l.price, name: l.name, ...extra });
const VALIDATE = "POST /api/cart/validate";

beforeEach(() => {
  vi.stubGlobal("matchMedia", () => ({ matches: true, addEventListener() {}, removeEventListener() {} }));
  cart.set([]);
  inFlight.set(0);
});

describe("Stepper", () => {
  it("menambah, mengurangi, dan membatasi jumlah", async () => {
    const onchange = vi.fn();
    const s = render(Stepper, { value: 2, max: 3, label: "jumlah", onchange });
    await click(s.button("Tambah jumlah"));
    await click(s.button("Kurangi jumlah"));
    expect(onchange.mock.calls).toEqual([[3], [1]]);
    const input = s.field("jumlah");
    for (const [typed, want] of [["99", "3"], ["0", "1"], ["-4", "1"], ["", "1"], ["2.9", "2"]]) {
      fill(input, typed);
      expect(input.value, `ketik ${typed}`).toBe(want);
    }
  });

  it("tombol mati di batas dan saat dinonaktifkan", () => {
    const low = render(Stepper, { value: 1, max: 1, label: "a", onchange: vi.fn() });
    expect([low.button("Kurangi a").disabled, low.button("Tambah a").disabled]).toEqual([true, true]);
    const off = render(Stepper, { value: 2, label: "b", disabled: true, onchange: vi.fn() });
    expect([off.button("Kurangi b").disabled, off.button("Tambah b").disabled, off.field("b").disabled]).toEqual([true, true, true]);
  });
});

describe("CartBadge", () => {
  it("menjumlahkan barang dan tersembunyi saat kosong", async () => {
    const s = render(CartBadge, {});
    const badge = document.querySelector("[data-testid=cart-count]")!;
    expect(badge.classList.contains("hidden")).toBe(true);
    cart.set([line(1, { quantity: 2 }), line(2)]);
    await settle();
    expect(s.text()).toBe("3 barang");
    expect(badge.classList.contains("hidden")).toBe(false);
  });

  it("menunggu animasi barang mendarat sebelum angkanya berubah", async () => {
    const s = render(CartBadge, {});
    inFlight.set(1);
    cart.set([line(1)]);
    await settle();
    expect(s.text()).toBe("0 barang");
    inFlight.set(0);
    await settle();
    expect(s.text()).toBe("1 barang");
  });
});

describe("CartView", () => {
  it("kosong: tampilkan ajakan belanja tanpa memanggil API", async () => {
    const net = api({});
    const s = render(CartView, { latest: [] });
    await settle();
    expect(s.text()).toContain("Keranjang masih kosong");
    expect(s.link("Lihat semua produk").getAttribute("href")).toBe("/products");
    expect(net.calls).toEqual([]);
  });

  it("memeriksa stok ke server lalu membuka tombol checkout", async () => {
    const lines = [line(1, { quantity: 2 }), line(2)];
    cart.set(lines);
    const wait = deferred<unknown>();
    const net = api({ [VALIDATE]: () => wait.promise });
    const s = render(CartView, { latest: [] });
    await settle();
    expect(s.button("Checkout").disabled, "belum diperiksa").toBe(true);
    wait.resolve({ items: lines.map((l) => ok(l)) });
    await settle();
    expect(net.calls[0].body).toEqual({ items: [{ variantId: 1, quantity: 2 }, { variantId: 2, quantity: 1 }] });
    expect(s.link("Checkout").getAttribute("href")).toBe("/checkout");
    expect(s.text()).toContain("Subtotal, 3 barang Rp 30.000");
  });

  it.each([
    ["stok kurang", { available: false, stock: 1 }, "Stok tinggal 1"],
    ["produk dihapus", { found: false, available: false }, "Produk tidak tersedia"],
  ])("%s: beri peringatan dan tahan checkout", async (_, extra, text) => {
    const l = line(1, { quantity: 2 });
    cart.set([l]);
    api({ [VALIDATE]: { items: [ok(l, extra)] } });
    const s = render(CartView, { latest: [] });
    await settle();
    expect(s.alert()).toBe(text);
    expect(s.button("Checkout").disabled).toBe(true);
  });

  it("memakai harga dan nama terbaru dari server", async () => {
    const l = line(1);
    cart.set([l]);
    api({ [VALIDATE]: { items: [ok(l, { price: 25000, name: "Nama baru" })] } });
    const s = render(CartView, { latest: [] });
    await settle();
    expect(s.text()).toContain("Nama baru");
    expect(cart.get()[0]).toMatchObject({ price: 25000, name: "Nama baru", quantity: 1 });
  });

  it("server gagal: pesan tampil dan checkout ditahan", async () => {
    cart.set([line(1)]);
    const net = api({ [VALIDATE]: fail(500, "internal_error", "Terjadi kesalahan pada server") });
    const s = render(CartView, { latest: [] });
    await settle();
    expect(s.text()).toContain("Terjadi kesalahan pada server");
    expect(s.button("Checkout").disabled).toBe(true);
    net.routes[VALIDATE] = () => { throw new TypeError("offline"); };
    await click(s.button("Tambah jumlah Barang 1"));
    expect(s.text()).toContain("Gagal memeriksa stok. Coba lagi nanti.");
    net.routes[VALIDATE] = { items: [ok(line(1))] };
    await click(s.button("Tambah jumlah Barang 1"));
    expect(s.link("Checkout")).toBeTruthy();
  });

  it("mengubah jumlah dan menghapus barang", async () => {
    cart.set([line(1), line(2)]);
    const net = api({ [VALIDATE]: (b: any) => ({ items: b.items.map((i: any) => ok(line(i.variantId))) }) });
    const s = render(CartView, { latest: [] });
    await settle();
    await click(s.button("Tambah jumlah Barang 1"));
    expect(net.calls.at(-1)!.body.items[0]).toEqual({ variantId: 1, quantity: 2 });
    await click(s.button("Hapus Barang 1"));
    await click(s.button("Hapus Barang 2"));
    expect(cart.get()).toEqual([]);
    expect(s.text()).toContain("Keranjang masih kosong");
    expect(page.href).toBe("");
  });

  it("jawaban server yang terlambat tidak mengembalikan jumlah lama atau barang yang sudah dihapus", async () => {
    cart.set([line(1), line(2)]);
    const first = deferred<unknown>();
    const replies = [first.promise];
    api({ [VALIDATE]: (b: any) => replies.shift() ?? { items: b.items.map((i: any) => ok(line(i.variantId), { price: 12000 })) } });
    const s = render(CartView, { latest: [] });
    await settle();
    await click(s.button("Tambah jumlah Barang 1"));
    await click(s.button("Hapus Barang 2"));
    first.resolve({ items: [ok(line(1), { price: 11000 }), ok(line(2), { price: 11000 })] });
    await settle();
    expect(cart.get()).toEqual([line(1, { quantity: 2, price: 12000 })]);
  });
});
