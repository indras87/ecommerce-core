// @vitest-environment happy-dom
import { beforeEach, describe, expect, it } from "vitest";
import { api, click, deferred, fail, fill, page, render, settle } from "../test/render";
import { cart, type CartLine } from "../stores/cart";
import CheckoutForm from "./CheckoutForm.svelte";

const RATES = "POST /api/shipping/rates";
const VOUCHER = "POST /api/vouchers/check";
const PAY = "POST /api/checkout";
const line: CartLine = { variantId: 7, quantity: 2, name: "Kaos", sku: "K", size: "m", color: "black", image: "", price: 50000 };
const rates = { rates: [{ courier: "JNE", service: "REG", price: 15000, estimatedDays: "2-3" }, { courier: "JNE", service: "YES", price: 30000, estimatedDays: "1" }] };
const address = { "Nama penerima": "Budi Santoso", Telepon: "081234567890", Alamat: "Jl. Melati No. 5", Kecamatan: "Coblong", Kota: "Bandung", Provinsi: "Jawa Barat", "Kode pos": "40132" };
const items = [{ variantId: 7, quantity: 2 }];
const sent = { recipientName: "Budi Santoso", phone: "081234567890", address: "Jl. Melati No. 5", district: "Coblong", city: "Bandung", province: "Jawa Barat", postalCode: "40132", areaId: "" };

beforeEach(() => cart.set([line]));

function open(routes: Parameters<typeof api>[0]) {
  const net = api(routes);
  const s = render(CheckoutForm, {});
  const isi = (change: Record<string, string> = {}) => Object.entries({ ...address, ...change }).forEach(([k, v]) => fill(s.field(k), v));
  const rate = (i: number) => document.querySelectorAll<HTMLInputElement>("input[name=rate]")[i];
  return { net, s, isi, rate, ongkir: async () => (isi(), await settle(), await click(s.button("Cek ongkir"))) };
}

describe("CheckoutForm", () => {
  it("keranjang kosong: arahkan ke produk", async () => {
    cart.set([]);
    const { s } = open({});
    await settle();
    expect(s.text()).toContain("Keranjang masih kosong");
    expect(s.link("Lihat produk").getAttribute("href")).toBe("/products");
  });

  it("ringkasan menautkan syarat dan kebijakan privasi", async () => {
    const { s } = open({});
    await settle();
    expect(s.link("syarat").getAttribute("href")).toBe("/syarat");
    expect(s.link("kebijakan privasi").getAttribute("href")).toBe("/kebijakan-privasi");
  });

  it("alamat sebelumnya terisi otomatis, bisa diganti, dan ongkir lama dibuang", async () => {
    const old = [{ recipientName: "Budi", phone: "081234567890", address: "Jl. A No. 1", district: "Coblong", city: "Bandung", province: "Jawa Barat", postalCode: "40132" },
      { recipientName: "Sari", phone: "081298765432", address: "Jl. B No. 2", district: "Lengkong", city: "Bandung", province: "Jawa Barat", postalCode: "40261" }];
    api({ [RATES]: rates });
    const s = render(CheckoutForm, { addresses: old });
    await settle();
    expect(s.field("Nama penerima").value).toBe("Budi");
    await click(s.button("Cek ongkir"));
    expect(document.querySelectorAll("input[name=rate]")).toHaveLength(2);
    fill(document.querySelector("select")!, "1");
    await settle();
    expect(s.field("Nama penerima").value).toBe("Sari");
    expect(document.querySelectorAll("input[name=rate]")).toHaveLength(0);
  });

  it("harga berubah: total baru tampil, tidak pindah halaman, Bayar kedua mengirim total baru", async () => {
    let n = 0;
    const { s, net, ongkir, rate } = open({
      [RATES]: rates,
      "POST /api/cart/validate": { items: [{ variantId: 7, price: 60000 }] },
      [PAY]: () => (++n === 1 ? fail(409, "price_changed", "Harga berubah", { total: 135000 }) : { orderId: 1, total: 135000, payment: { reference: "r", redirectUrl: "http://bayar.test/r", expiresAt: "" } }),
    });
    await ongkir();
    await click(rate(0));
    await click(s.button("Bayar"));
    expect(page.href).toBe("");
    expect(s.text()).toContain("Total baru Rp 135.000");
    expect(document.querySelectorAll("input[name=rate]"), "tarif tidak dibuang").toHaveLength(2);
    expect(cart.get()[0].price).toBe(60000);
    await click(s.button("Bayar"));
    expect(net.calls.at(-1)!.body.expectedTotal).toBe(135000);
    expect(page.href).toBe("http://bayar.test/r");
  });

  it("alamat tidak valid: pesan di tiap kolom, API tidak dipanggil", async () => {
    const { s, net } = open({});
    await click(s.button("Cek ongkir"));
    expect(document.querySelectorAll(".field-error").length).toBe(7);
    expect(s.field("Telepon").getAttribute("aria-invalid")).toBe("true");
    expect(document.getElementById(s.field("Telepon").getAttribute("aria-describedby")!)!.textContent).toContain("9 sampai 15 digit");
    expect(net.calls).toEqual([]);
  });

  it("alur lengkap: ongkir, voucher, bayar, keranjang kosong, pindah ke halaman pembayaran", async () => {
    const { s, net, ongkir, rate } = open({
      [RATES]: rates,
      [VOUCHER]: { code: "HEMAT10", itemDiscount: 10000, shippingDiscount: 5000 },
      [PAY]: { orderId: 9, total: 100000, payment: { reference: "PAY-1", redirectUrl: "http://bayar.test/PAY-1", expiresAt: "" } },
    });
    expect(s.button("Bayar").disabled).toBe(true);
    await ongkir();
    expect(net.calls[0]).toMatchObject({ token: "Bearer token-uji", body: { address: sent, items } });
    expect(s.button("Bayar").disabled, "belum pilih kurir").toBe(true);
    await click(rate(0));
    expect(s.text()).toContain("Total Rp 115.000");
    fill(s.field("Kode voucher"), " hemat10 ");
    await settle();
    await click(s.button("Pakai"));
    expect(net.calls[1].body).toEqual({ code: "hemat10", items, shippingCost: 15000 });
    expect(s.text()).toContain("Voucher HEMAT10 dipakai.");
    expect(s.text()).toContain("Diskon barang -Rp 10.000");
    expect(s.text()).toContain("Total Rp 100.000");
    await click(s.button("Bayar"));
    expect(net.calls[2].body).toEqual({ items, address: sent, shipping: { courier: "JNE", service: "REG" }, voucherCode: "HEMAT10", expectedTotal: 100000 });
    expect(cart.get()).toEqual([]);
    expect(page.href).toBe("http://bayar.test/PAY-1");
  });

  it("ganti kurir: potongan voucher dihitung ulang dengan ongkir baru", async () => {
    const { s, net, ongkir, rate } = open({ [RATES]: rates, [VOUCHER]: (b: any) => ({ code: "ONGKIR", itemDiscount: 0, shippingDiscount: Math.min(b.shippingCost, 20000) }) });
    await ongkir();
    await click(rate(0));
    fill(s.field("Kode voucher"), "ONGKIR");
    await settle();
    await click(s.button("Pakai"));
    expect(s.text()).toContain("Diskon ongkir -Rp 15.000");
    await click(rate(1));
    expect(net.calls.at(-1)!.body.shippingCost).toBe(30000);
    expect(s.text()).toContain("Diskon ongkir -Rp 20.000");
    expect(s.text()).toContain("Total Rp 110.000");
  });

  it("voucher ditolak: pesan server tampil dan pembayaran tanpa voucher", async () => {
    const { s, net, ongkir, rate } = open({ [RATES]: rates, [VOUCHER]: fail(422, "voucher_expired", "Voucher sudah kedaluwarsa"), [PAY]: fail(502, "payment_provider_error", "Gagal membuat pembayaran, silakan coba lagi") });
    await ongkir();
    await click(rate(0));
    fill(s.field("Kode voucher"), "LAMA");
    await settle();
    await click(s.button("Pakai"));
    expect(s.text()).toContain("Voucher sudah kedaluwarsa");
    await click(s.button("Bayar"));
    expect(net.calls.at(-1)!.body).not.toHaveProperty("voucherCode");
    expect(s.alert()).toContain("Gagal membuat pembayaran");
    expect(cart.get(), "keranjang tetap").toEqual([line]);
    expect(s.button("Bayar").disabled, "bisa dicoba lagi").toBe(false);
  });

  it("stok habis saat membayar: sebutkan barang dan sisanya", async () => {
    const { s, ongkir, rate } = open({ [RATES]: rates, [PAY]: fail(409, "out_of_stock", "x", { items: [{ variantId: 7, available: 1 }, { variantId: 99, available: 0 }] }) });
    await ongkir();
    await click(rate(0));
    await click(s.button("Bayar"));
    expect(s.alert()).toContain("Stok tidak mencukupi.");
    expect(s.alert()).toContain("Kaos (M, Hitam): tersedia 1");
    expect(s.alert()).toContain("Varian 99: tersedia 0");
    expect(s.link("Buka keranjang").getAttribute("href")).toBe("/cart");
  });

  it("tidak ada kurir, dan ongkir gagal", async () => {
    const { s, net, ongkir } = open({ [RATES]: { rates: [] } });
    await ongkir();
    expect(s.alert()).toBe("Tidak ada layanan pengiriman untuk alamat ini.");
    net.routes[RATES] = () => { throw new TypeError("offline"); };
    await click(s.button("Cek ongkir"));
    expect(s.alert()).toBe("Gagal mengambil ongkir. Coba lagi nanti.");
  });

  it("klik Bayar dua kali hanya membuat satu pesanan", async () => {
    const wait = deferred<unknown>();
    const { s, net, ongkir, rate } = open({ [RATES]: rates, [PAY]: () => wait.promise });
    await ongkir();
    await click(rate(0));
    const bayar = s.button("Bayar");
    bayar.click();
    bayar.click();
    await settle();
    expect(net.calls.filter((c) => c.path === "/api/checkout").length).toBe(1);
    wait.resolve({ payment: { redirectUrl: "http://bayar.test" } });
    await settle();
  });

  it("alamat diubah: ongkir lama dihapus, termasuk yang jawabannya baru datang", async () => {
    const wait = deferred<unknown>();
    const { s, net, isi, ongkir, rate } = open({ [RATES]: rates });
    await ongkir();
    await click(rate(0));
    isi({ Kota: "Jayapura" });
    await settle();
    expect(rate(0)).toBeUndefined();
    expect(s.button("Bayar").disabled).toBe(true);

    net.routes[RATES] = () => wait.promise;
    s.button("Cek ongkir").click();
    await settle();
    isi({ Kota: "Merauke" });
    await settle();
    wait.resolve(rates);
    await settle();
    expect(rate(0), "ongkir untuk alamat lama").toBeUndefined();
    expect(s.alert()).toBe("Alamat atau keranjang berubah. Cek ongkir lagi.");
    expect(s.button("Cek ongkir").disabled, "tetap bisa dicek ulang").toBe(false);
  });

  it("jawaban voucher untuk ongkir lama tidak menimpa hitungan ongkir baru", async () => {
    const slow = deferred<unknown>();
    const potong = (n: number) => ({ code: "ONGKIR", itemDiscount: 0, shippingDiscount: n });
    const { s, net, ongkir, rate } = open({ [RATES]: rates, [VOUCHER]: potong(15000) });
    await ongkir();
    await click(rate(0));
    fill(s.field("Kode voucher"), "ONGKIR");
    await settle();
    await click(s.button("Pakai"));
    net.routes[VOUCHER] = (b: any) => (b.shippingCost === 30000 ? slow.promise : potong(15000));
    await click(rate(1)); // jawabannya tertunda
    await click(rate(0));
    slow.resolve(potong(30000));
    await settle();
    expect(s.text()).toContain("Diskon ongkir -Rp 15.000");
  });

  it("kurir diganti selagi voucher pertama diperiksa: dihitung dengan ongkir baru", async () => {
    const wait = deferred<unknown>();
    const { s, ongkir, rate } = open({ [RATES]: rates, [VOUCHER]: (b: any) => (b.shippingCost === 15000 ? wait.promise : { code: "ONGKIR", itemDiscount: 0, shippingDiscount: 30000 }) });
    await ongkir();
    await click(rate(0));
    fill(s.field("Kode voucher"), "ONGKIR");
    await settle();
    await click(s.button("Pakai"));
    await click(rate(1));
    wait.resolve({ code: "ONGKIR", itemDiscount: 0, shippingDiscount: 15000 });
    await settle();
    expect(s.text()).toContain("Diskon ongkir -Rp 30.000");
  });
});
