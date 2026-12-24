// @vitest-environment happy-dom
import type { OrderView } from "@core/shared";
import { describe, expect, it, vi } from "vitest";
import { api, chooseFiles, click, deferred, fail, fill, image, page, render, settle } from "../test/render";
import PaymentStatus from "./PaymentStatus.svelte";
import PhotoUploader from "./PhotoUploader.svelte";
import Receipt from "./Receipt.svelte";
import ReturnActions from "./ReturnActions.svelte";
import ReturnForm from "./ReturnForm.svelte";

const PAYMENT = "GET /api/orders/9/payment";
const ORDER = "GET /api/orders/9";
const CLOUD = "POST /v1_1/demo/image/upload";
const pay = (status: string, extra = {}) => ({ orderId: 9, status, amount: 115000, expiresAt: "2030-01-01T10:00:00Z", redirectUrl: null, provider: "dummy", reference: "PAY-1", ...extra });
const order = (extra = {}) => ({
  id: 9, status: "paid", createdAt: "2030-01-01T03:00:00Z", subtotal: 100000, itemDiscount: 0, shippingCost: 15000, shippingDiscount: 0, total: 115000, refundedAmount: 0, voucherCode: null,
  items: [{ id: 1, name: "Kaos", sku: "K", size: "m", color: "black", image: "", price: 50000, quantity: 2 }],
  address: { recipientName: "Budi", phone: "081234567890", address: "Jl. A", district: "D", city: "Bandung", province: "Jawa Barat", postalCode: "40132" },
  payment: { status: "paid", amount: 115000, paidAt: "2030-01-01T03:05:00Z" }, shipment: null, refunds: [], returns: [],
  events: [{ type: "payment_paid", data: { reference: "PAY-1", method: "QRIS" }, createdAt: "2030-01-01T03:05:00Z" }],
  ...extra,
}) as unknown as OrderView;

describe("PaymentStatus", () => {
  it("lunas: tampilkan struk dan bisa dicetak", async () => {
    api({ [PAYMENT]: pay("paid"), [ORDER]: order() });
    const print = vi.fn();
    vi.stubGlobal("print", print);
    const s = render(PaymentStatus, { orderId: 9 });
    expect(s.text()).toBe("Memeriksa pembayaran…");
    await settle();
    expect(s.text()).toContain("Pembayaran berhasil");
    expect(document.querySelector("[aria-label='Struk pesanan #9']")).toBeTruthy();
    await click(s.button("Cetak struk"));
    expect(print).toHaveBeenCalledOnce();
  });

  it("lunas tetapi struk gagal dimuat: tetap berhasil, cetak dimatikan", async () => {
    api({ [PAYMENT]: pay("paid"), [ORDER]: fail(500, "internal_error", "x") });
    const s = render(PaymentStatus, { orderId: 9 });
    await settle();
    expect(s.text()).toContain("Pembayaran berhasil");
    expect(s.text()).toContain("Struk belum bisa dimuat");
    expect(s.button("Cetak struk").disabled).toBe(true);
  });

  it.each([["failed", "Pembayaran gagal"], ["expired", "Pembayaran kedaluwarsa"]])("%s: jelaskan pesanan dibatalkan", async (status, title) => {
    api({ [PAYMENT]: pay(status) });
    const s = render(PaymentStatus, { orderId: 9 });
    await settle();
    expect(s.text()).toContain(title);
    expect(s.text()).toContain("stok dikembalikan");
  });

  it("pesanan milik orang lain: tidak ditemukan dan berhenti memeriksa", async () => {
    vi.useFakeTimers();
    const net = api({ [PAYMENT]: fail(404, "not_found", "x") });
    const s = render(PaymentStatus, { orderId: 9 });
    await settle();
    expect(s.text()).toContain("Pesanan tidak ditemukan");
    await vi.advanceTimersByTimeAsync(60000);
    expect(net.calls.length).toBe(1);
  });

  it("menunggu: periksa tiap 2 detik, berhenti setelah 15 kali, lalu beri tautan bayar", async () => {
    vi.useFakeTimers();
    const net = api({ [PAYMENT]: pay("pending", { redirectUrl: "http://bayar.test/PAY-1" }) });
    const s = render(PaymentStatus, { orderId: 9 });
    await vi.advanceTimersByTimeAsync(2000);
    expect(net.calls.length).toBe(2);
    await vi.advanceTimersByTimeAsync(120000);
    await settle();
    expect(net.calls.length).toBe(15);
    expect(s.text()).toContain("Menunggu pembayaran");
    expect(s.link("Bayar sekarang").getAttribute("href")).toBe("http://bayar.test/PAY-1");
  });

  it("gangguan jaringan sesaat: tetap mencoba sampai lunas", async () => {
    vi.useFakeTimers();
    const net = api({ [PAYMENT]: () => { throw new TypeError("offline"); }, [ORDER]: order() });
    const s = render(PaymentStatus, { orderId: 9 });
    await settle();
    expect(s.text()).toBe("Gagal memeriksa pembayaran.");
    net.routes[PAYMENT] = pay("paid");
    await vi.advanceTimersByTimeAsync(2000);
    await settle();
    expect(s.text()).toContain("Pembayaran berhasil");
  });
});

describe("Receipt", () => {
  it("memuat nomor, waktu WIB, metode, referensi, barang, dan total", () => {
    const s = render(Receipt, { order: order() });
    for (const t of ["Pesanan #9", "10.05 WIB", "Pembayaran QRIS", "Referensi PAY-1", "Kaos M, Hitam", "2 × Rp 50.000", "Subtotal, 2 barang Rp 100.000", "Ongkir Rp 15.000", "TOTAL Rp 115.000", "Budi Bandung, Jawa Barat", "Lunas"]) expect(s.text()).toContain(t);
    for (const t of ["Diskon", "direfund"]) expect(s.text()).not.toContain(t);
  });

  it("diskon, voucher, dan refund hanya tampil bila ada", () => {
    const s = render(Receipt, { order: order({ voucherCode: "HEMAT10", itemDiscount: 10000, shippingDiscount: 5000, refundedAmount: 20000 }) });
    for (const t of ["Diskon barang (HEMAT10) -Rp 10.000", "Diskon ongkir (HEMAT10) -Rp 5.000", "Sudah direfund Rp 20.000"]) expect(s.text()).toContain(t);
  });
});

describe("PhotoUploader", () => {
  const input = () => document.querySelector<HTMLInputElement>("input[type=file]")!;

  it("mengunggah lalu bisa dihapus; tombol tambah hilang setelah 3 foto", async () => {
    let n = 0;
    const net = api({ [CLOUD]: () => ({ secure_url: `https://res.cloudinary.com/demo/${++n}.jpg` }) });
    const s = render(PhotoUploader, {});
    chooseFiles(input(), image("a.jpg"), image("b.jpg"), image("c.jpg"), image("d.jpg"));
    await settle();
    await settle();
    expect(net.calls.length, "yang keempat tidak diunggah").toBe(3);
    expect(document.querySelectorAll("img").length).toBe(3);
    expect(input()).toBeNull();
    await click(s.button("Hapus foto 2"));
    expect([...document.querySelectorAll("img")].map((i) => i.src)).toEqual(["https://res.cloudinary.com/demo/1.jpg", "https://res.cloudinary.com/demo/3.jpg"]);
    expect(input()).toBeTruthy();
  });

  it("berkas salah atau terlalu besar ditolak tanpa diunggah", async () => {
    const net = api({});
    const s = render(PhotoUploader, {});
    chooseFiles(input(), new File(["x"], "a.pdf", { type: "application/pdf" }));
    await settle();
    expect(s.alert()).toBe("File harus berupa gambar");
    chooseFiles(input(), image("besar.jpg", 5 * 1024 * 1024 + 1));
    await settle();
    expect(s.alert()).toBe("Ukuran gambar maksimal 5 MB");
    chooseFiles(input());
    await settle();
    expect(net.calls).toEqual([]);
  });

  it("bar tiap foto, tanda selesai per foto, lalu ringkasan", async () => {
    const waits = [deferred<object>(), deferred<object>()];
    let n = 0;
    const net = api({ [CLOUD]: () => waits[n++].promise });
    const s = render(PhotoUploader, {});
    const bar = (name: string) => document.querySelector<HTMLProgressElement>(`progress[aria-label="Unggahan ${name}"]`)!;
    chooseFiles(input(), image("a.jpg"), image("b.jpg"));
    await settle();
    expect(s.text()).toContain("Menghubungkan… Menghubungkan…");
    net.progress(0, 45);
    net.progress(1, 100);
    await settle();
    expect([bar("a.jpg").value, bar("b.jpg").value]).toEqual([45, 100]);
    expect(s.text()).toContain("45% Memproses…");
    waits[1].resolve({ secure_url: "https://res.cloudinary.com/demo/b.jpg" });
    await settle();
    expect(s.text()).toMatch(/45% Selesai .*Mengunggah, 1 dari 2 foto selesai…/);
    waits[0].resolve({ secure_url: "https://res.cloudinary.com/demo/a.jpg" });
    await settle();
    expect(s.text()).toContain("✓ 2 foto selesai diunggah");
    expect(document.querySelector("progress")).toBeNull();
    expect([...document.querySelectorAll("img")].map((i) => i.src), "urutan sesuai pilihan").toEqual(["https://res.cloudinary.com/demo/a.jpg", "https://res.cloudinary.com/demo/b.jpg"]);
  });

  it("satu foto gagal: foto lain tetap masuk", async () => {
    let n = 0;
    api({ [CLOUD]: () => (++n === 1 ? new Response("{}", { status: 500 }) : { secure_url: "https://res.cloudinary.com/demo/2.jpg" }) });
    const s = render(PhotoUploader, {});
    chooseFiles(input(), image("a.jpg"), image("b.jpg"));
    await settle();
    await settle();
    expect(s.alert()).toBe("Gagal mengunggah gambar");
    expect(document.querySelectorAll("img").length).toBe(1);
    expect(s.text()).toContain("✓ 1 foto selesai diunggah");
  });
});

describe("ReturnForm", () => {
  const SUBMIT = "POST /api/orders/9/returns";
  const items = [{ id: 1, name: "Kaos", size: "m", color: "black", quantity: 3 }, { id: 2, name: "Topi", size: "l", color: "red", quantity: 1 }];

  it("kosong: pesan di setiap bagian, API tidak dipanggil", async () => {
    const net = api({});
    const s = render(ReturnForm, { orderId: 9, items });
    await click(s.button("Kirim pengajuan"));
    for (const t of ["Pilih minimal 1 barang", "Pilih alasan retur", "Deskripsi harus 10 sampai 1000 karakter"]) expect(s.text()).toContain(t);
    expect(net.calls).toEqual([]);
  });

  it("mengirim hanya barang yang dipilih beserta foto, lalu buka halaman retur", async () => {
    const net = api({ [SUBMIT]: { id: 31 }, [CLOUD]: { secure_url: "https://res.cloudinary.com/demo/1.jpg" } });
    const s = render(ReturnForm, { orderId: 9, items });
    await click(s.field(/^Kaos/));
    await click(s.button("Tambah jumlah Kaos"));
    fill(s.field("Alasan"), "damaged");
    fill(s.field("Deskripsi"), "  Jahitan lengan robek.  ");
    chooseFiles(document.querySelector<HTMLInputElement>("input[type=file]")!, image("a.jpg"));
    await settle();
    await settle();
    await click(s.button("Kirim pengajuan"));
    expect(net.calls.at(-1)!.body).toEqual({ items: [{ orderItemId: 1, quantity: 2 }], reason: "damaged", description: "Jahitan lengan robek.", photoUrls: ["https://res.cloudinary.com/demo/1.jpg"] });
    expect(page.href).toBe("/returns/31");
  });

  it("jumlah tidak bisa melebihi yang dibeli", async () => {
    api({});
    const s = render(ReturnForm, { orderId: 9, items });
    await click(s.field(/^Topi/));
    expect(s.button("Tambah jumlah Topi").disabled).toBe(true);
  });

  it("tidak bisa dikirim selagi foto diunggah; pesan server tampil bila ditolak", async () => {
    const wait = deferred<unknown>();
    api({ [CLOUD]: () => wait.promise, [SUBMIT]: fail(409, "return_window_closed", "Batas waktu pengajuan retur sudah lewat") });
    const s = render(ReturnForm, { orderId: 9, items });
    chooseFiles(document.querySelector<HTMLInputElement>("input[type=file]")!, image("a.jpg"));
    await settle();
    expect(s.button("Kirim pengajuan").disabled).toBe(true);
    wait.resolve({ secure_url: "https://res.cloudinary.com/demo/1.jpg" });
    await settle();
    await click(s.field(/^Kaos/));
    fill(s.field("Alasan"), "damaged");
    fill(s.field("Deskripsi"), "Jahitan lengan robek.");
    await click(s.button("Kirim pengajuan"));
    expect(s.alert()).toBe("Batas waktu pengajuan retur sudah lewat");
    expect(s.button("Kirim pengajuan").disabled).toBe(false);
    expect(page.href).toBe("");
  });
});

describe("ReturnActions", () => {
  it("batalkan hanya setelah dikonfirmasi", async () => {
    const net = api({ "POST /api/returns/3/cancel": {} });
    const ask = vi.fn(() => false);
    vi.stubGlobal("confirm", ask);
    const s = render(ReturnActions, { id: 3, status: "requested" });
    await click(s.button("Batalkan pengajuan"));
    expect(net.calls).toEqual([]);
    ask.mockReturnValue(true);
    await click(s.button("Batalkan pengajuan"));
    expect(net.calls.length).toBe(1);
    expect(page.reload).toHaveBeenCalledOnce();
  });

  it("kirim resi: periksa isian, rapikan spasi, tampilkan penolakan server", async () => {
    const PATH = "POST /api/returns/3/ship-back";
    const net = api({ [PATH]: fail(409, "invalid_return_state", "Status retur tidak mengizinkan aksi ini") });
    const s = render(ReturnActions, { id: 3, status: "approved" });
    await click(s.button("Kirim resi"));
    expect(s.alert()).toBe("Kurir harus 2 sampai 50 karakter");
    fill(s.field("Kurir"), " JNE ");
    fill(s.field("Nomor resi"), "a b!");
    await click(s.button("Kirim resi"));
    expect(s.alert()).toContain("Nomor resi 3 sampai 50 karakter");
    expect(net.calls).toEqual([]);
    fill(s.field("Nomor resi"), " JNE-123 ");
    await click(s.button("Kirim resi"));
    expect(net.calls[0].body).toEqual({ courier: "JNE", trackingNumber: "JNE-123" });
    expect(s.alert()).toBe("Status retur tidak mengizinkan aksi ini");
    expect(page.reload).not.toHaveBeenCalled();
    net.routes[PATH] = {};
    await click(s.button("Kirim resi"));
    expect(page.reload).toHaveBeenCalledOnce();
  });

  it.each(["shipped_back", "received", "refunded", "rejected", "cancelled"] as const)("status %s: tidak ada aksi", (status) => {
    expect(render(ReturnActions, { id: 3, status }).buttons(/./)).toEqual([]);
  });
});
