// @vitest-environment happy-dom
import type { Banner, Category, ProductDetail, VoucherAdmin } from "@core/shared";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { api, chooseFiles, click, deferred, fail, fill, image, page, render, settle } from "../test/render";
import BannerForm from "./BannerForm.svelte";
import CategoryManager from "./CategoryManager.svelte";
import DeleteButton from "./DeleteButton.svelte";
import ImageField from "./ImageField.svelte";
import OrdersChart from "./OrdersChart.svelte";
import PhotoList from "./PhotoList.svelte";
import ProductForm from "./ProductForm.svelte";
import UserForm from "./UserForm.svelte";
import VoucherForm from "./VoucherForm.svelte";

const chart = vi.hoisted(() => ({ made: [] as any[], destroyed: 0 }));
vi.mock("chart.js", () => ({
  Chart: class {
    static register() {}
    static defaults = { font: {} };
    constructor(_: unknown, config: unknown) { chart.made.push(config); }
    destroy() { chart.destroyed++; }
  },
  BarController: {}, BarElement: {}, CategoryScale: {}, LinearScale: {}, Tooltip: {},
}));

const CLOUD = "POST /v1_1/demo/image/upload";
const url = (n: string | number) => `https://res.cloudinary.com/demo/image/upload/${n}.jpg`;
const files = () => [...document.querySelectorAll<HTMLInputElement>("input[type=file]")];
const answer = async (label: string) => {
  const b = [...document.querySelectorAll<HTMLButtonElement>("dialog button")].find((x) => x.textContent === label)!;
  b.closest("dialog")!.close(b.value);
  await settle();
};
beforeEach(() => {
  Element.prototype.scrollIntoView = vi.fn();
});

describe("DeleteButton", () => {
  const PATH = "DELETE /api/admin/banners/3";
  it("batal: tidak menghapus; setuju: menghapus lalu memuat ulang", async () => {
    const net = api({ [PATH]: undefined });
    const s = render(DeleteButton, { endpoint: "/api/admin/banners/3", title: "Hapus banner?", confirmText: "Tidak bisa dibatalkan." });
    await click(s.button("Hapus"));
    expect(document.querySelector("dialog")!.textContent).toContain("Tidak bisa dibatalkan.");
    await answer("Batal");
    expect(net.calls).toEqual([]);
    expect(document.querySelector("dialog"), "dialog dibersihkan").toBeNull();
    await click(s.button("Hapus"));
    await answer("Hapus");
    expect(net.calls.length).toBe(1);
    expect(page.reload).toHaveBeenCalledOnce();
  });

  it("pindah halaman bila diminta; error khusus diterjemahkan", async () => {
    const net = api({ [PATH]: fail(409, "in_use", "x") });
    const s = render(DeleteButton, { endpoint: "/api/admin/banners/3", redirectTo: "/banners", messages: { in_use: "Masih dipakai" } });
    await click(s.button("Hapus"));
    await answer("Hapus");
    expect(s.alert()).toBe("Masih dipakai");
    expect(s.button("Hapus").disabled).toBe(false);
    net.routes[PATH] = undefined;
    await click(s.button("Hapus"));
    await answer("Hapus");
    expect(page.href).toBe("/banners");
  });
});

describe("CategoryManager", () => {
  const cats = [{ id: 1, name: "Kaos", slug: "kaos" }, { id: 2, name: "Topi", slug: "topi" }] as Category[];
  const LIST = "GET /api/categories";

  it("menambah: slug mengikuti nama sampai diubah sendiri, lalu daftar dimuat ulang", async () => {
    const net = api({ "POST /api/admin/categories": {}, [LIST]: { items: [...cats, { id: 3, name: "Tas Ransel", slug: "ransel" }], total: 3 } });
    const s = render(CategoryManager, { initial: cats });
    fill(s.field("Nama"), "Tas Ransel");
    await settle();
    expect(s.field("Slug").value).toBe("tas-ransel");
    fill(s.field("Slug"), "ransel");
    fill(s.field("Nama"), " Tas Ransel ");
    await settle();
    expect(s.field("Slug").value).toBe("ransel");
    await click(s.button("Tambah"));
    expect(net.calls[0].body).toEqual({ name: "Tas Ransel", slug: "ransel", sizeGuide: "" });
    expect(s.text()).toContain("Tas Ransel ransel");
    expect(s.field("Nama").value).toBe("");
  });

  it("mengubah, membatalkan ubah, dan slug bentrok", async () => {
    const PUT = "PUT /api/admin/categories/1";
    const net = api({ [PUT]: fail(409, "slug_taken", "x"), [LIST]: { items: cats, total: 2 } });
    const s = render(CategoryManager, { initial: cats });
    await click(s.button("Ubah Kaos"));
    await click(s.button("Batal"));
    expect(s.button("Ubah Kaos")).toBeTruthy();
    await click(s.button("Ubah Kaos"));
    const row = document.querySelector("table [aria-label=Slug]") as HTMLInputElement;
    fill(row, "topi");
    await click(s.button("Simpan"));
    expect(net.calls[0].body).toEqual({ name: "Kaos", slug: "topi", sizeGuide: "" });
    expect(s.alert()).toBe("Slug sudah dipakai kategori lain.");
    expect(document.contains(row), "isian tetap terbuka").toBe(true);
    net.routes[PUT] = {};
    await click(s.button("Simpan"));
    expect(s.alert()).toBe("");
    expect(s.button("Ubah Kaos")).toBeTruthy();
  });

  it("menghapus kategori yang masih dipakai: jelaskan caranya", async () => {
    api({ "DELETE /api/admin/categories/1": fail(409, "category_in_use", "x") });
    const s = render(CategoryManager, { initial: cats });
    await click(s.button("Hapus Kaos"));
    await answer("Hapus");
    expect(s.alert()).toBe("Kategori masih dipakai produk, pindahkan produknya dulu.");
  });

  it("panduan ukuran ikut dikirim dan dipratinjau", async () => {
    const net = api({ "POST /api/admin/categories": {}, [LIST]: { items: cats, total: 2 } });
    const s = render(CategoryManager, { initial: cats });
    fill(s.field("Nama"), "Kemeja");
    fill(document.querySelector("textarea")!, "Ukuran;Dada\nM;100");
    await settle();
    expect(s.text()).toContain("1 ukuran, kolom: Ukuran, Dada");
    await click(s.button("Tambah"));
    expect(net.calls[0].body.sizeGuide).toBe("Ukuran;Dada\nM;100");
  });

  it("belum ada kategori", () => {
    expect(render(CategoryManager, { initial: [] }).text()).toContain("Belum ada kategori.");
  });
});

describe("ImageField", () => {
  it("unggah, ganti lewat URL, dan pesan gagal", async () => {
    const net = api({ [CLOUD]: { secure_url: url(1) } });
    const s = render(ImageField, { label: "Gambar" });
    chooseFiles(files()[0], image("a.jpg"));
    await settle();
    expect(s.field("URL gambar").value).toBe(url(1));
    expect(net.calls[0].body).toBeInstanceOf(FormData);
    chooseFiles(files()[0], new File(["x"], "a.txt", { type: "text/plain" }));
    await settle();
    expect(s.alert()).toBe("File harus berupa gambar");
    expect(s.field("URL gambar").value, "gambar lama tetap").toBe(url(1));
    fill(s.field("URL gambar"), url(2));
    await settle();
    expect(document.querySelector("img")!.src).toContain("2.jpg");
  });

  it("bar selama mengunggah, lalu tanda selesai", async () => {
    const wait = deferred<object>();
    const net = api({ [CLOUD]: () => wait.promise });
    const s = render(ImageField, { label: "Gambar" });
    chooseFiles(files()[0], image("a.jpg"));
    await settle();
    expect(s.text()).toContain("Menghubungkan…");
    net.progress(0, 60);
    await settle();
    expect(document.querySelector("progress")!.value).toBe(60);
    expect(s.text()).toContain("60%");
    expect(s.text()).not.toContain("Selesai");
    wait.resolve({ secure_url: url(1) });
    await settle();
    expect(document.querySelector("progress")).toBeNull();
    expect(s.text()).toContain("✓ Selesai diunggah");
  });
});

describe("PhotoList", () => {
  const urls = () => [...document.querySelectorAll("img")].map((i) => i.src.match(/(\w+)\.jpg/)![1]);

  it("urutkan dan hapus", async () => {
    const s = render(PhotoList, { photos: [url("a"), url("b"), url("c")] });
    expect(s.button("Geser foto 1 ke kiri").disabled).toBe(true);
    expect(s.button("Geser foto 3 ke kanan").disabled).toBe(true);
    await click(s.button("Geser foto 1 ke kanan"));
    expect(urls()).toEqual(["b", "a", "c"]);
    await click(s.button("Hapus foto 2"));
    expect(urls()).toEqual(["b", "c"]);
    expect(s.text()).toContain("2 dari 10 foto");
  });

  it("batas 10 foto: sisanya tidak diunggah; yang gagal disebut namanya", async () => {
    let n = 0;
    const net = api({ [CLOUD]: () => (++n === 1 ? new Response("{}", { status: 500 }) : { secure_url: url(`baru${n}`) }) });
    const s = render(PhotoList, { photos: Array.from({ length: 8 }, (_, i) => url(`p${i}`)) });
    chooseFiles(files()[0], image("rusak.jpg"), image("b.jpg"), image("c.jpg"));
    await settle();
    await settle();
    expect(net.calls.length).toBe(2);
    expect(s.alert()).toBe("1 foto tidak diunggah karena batasnya 10. | rusak.jpg: Gagal mengunggah gambar");
    expect(urls().length).toBe(9);
    chooseFiles(files()[0], image("d.jpg"));
    await settle();
    expect(files(), "penuh: tombol tambah hilang").toEqual([]);
  });
});

describe("PhotoList: kemajuan", () => {
  it("satu per satu: selesai, persen, dan menunggu", async () => {
    const waits = [deferred<object>(), deferred<object>()];
    let n = 0;
    const net = api({ [CLOUD]: () => waits[n++].promise });
    const s = render(PhotoList, {});
    chooseFiles(files()[0], image("a.jpg"), image("b.jpg"));
    await settle();
    net.progress(0, 30);
    await settle();
    expect(s.text()).toMatch(/30% Menunggu .*Mengunggah, 0 dari 2 foto selesai…/);
    waits[0].resolve({ secure_url: url("a") });
    await settle();
    net.progress(1, 100);
    await settle();
    expect(s.text()).toMatch(/Selesai Memproses… .*Mengunggah, 1 dari 2 foto selesai…/);
    waits[1].resolve({ secure_url: url("b") });
    await settle();
    expect(s.text()).toContain("✓ 2 foto selesai diunggah");
    expect(document.querySelector("progress")).toBeNull();
  });

  it("koneksi putus: berhenti, yang sudah selesai tetap masuk", async () => {
    let n = 0;
    const net = api({ [CLOUD]: () => { if (++n === 2) throw new TypeError("network"); return { secure_url: url("a") }; } });
    const s = render(PhotoList, {});
    chooseFiles(files()[0], ...["a", "b", "c", "d"].map((x) => image(`${x}.jpg`)));
    await settle();
    await settle();
    expect(net.calls.length).toBe(2);
    expect(s.alert()).toBe("b.jpg: Gagal mengunggah gambar. Periksa koneksi Anda. | 2 foto lain belum diunggah. Pilih lagi setelah koneksi pulih.");
    expect(s.text()).toContain("1 dari 10 foto");
  });
});

describe("ProductForm", () => {
  const cats = [{ id: 1, name: "Kaos", slug: "kaos" }] as Category[];
  const POST = "POST /api/admin/products";
  const saved = () => ({
    id: 3, name: "Kaos Polos", shortDescription: "Katun", description: "Bahan katun", categorySlug: "kaos", weightGrams: 200, images: { black: url("hitam") }, photos: [],
    variants: [{ id: 11, sku: "K-M", size: "m", color: "black", price: 50000, stock: 4 }, { id: 12, sku: "K-L", size: "l", color: "black", price: 50000, stock: 2 }],
  }) as unknown as ProductDetail;

  it("kosong: semua bagian wajib disebut dan layar digulir ke kesalahan pertama", async () => {
    const net = api({});
    const s = render(ProductForm, { categories: cats });
    await click(s.button("Buat produk"));
    for (const t of ["Harus 1 sampai 120 karakter", "Harus 1 sampai 60 karakter", "Harus 1 sampai 5000 karakter", "Pilih kategori", "Harus 1 sampai 100 varian"]) expect(s.text()).toContain(t);
    expect(Element.prototype.scrollIntoView).toHaveBeenCalled();
    expect(net.calls).toEqual([]);
  });

  it("membuat produk lengkap dengan varian, foto per warna, dan harga serentak", async () => {
    const net = api({ [CLOUD]: { secure_url: url("hitam") }, [POST]: { id: 3 } });
    const s = render(ProductForm, { categories: cats });
    fill(s.field("Nama"), " Kaos Polos ");
    fill(s.field("Deskripsi singkat (maks 60)"), "Katun");
    fill(s.field("Deskripsi"), "Bahan katun");
    fill(s.field("Kategori"), "kaos");
    await click(s.field("M"));
    await click(s.field("L"));
    await click(s.field("Hitam"));
    fill(s.field("Harga sama untuk semua"), "50000");
    await click(s.button("Isi ke semua varian"));
    fill(s.field("Stok M, Hitam"), "4");
    await click(s.button("Buat produk"));
    expect(s.text(), "foto warna wajib").toContain("Unggah gambar untuk warna ini");
    chooseFiles(files().at(-1)!, image("a.jpg"));
    await settle();
    await click(s.button("Buat produk"));
    expect(net.calls.at(-1)!.body).toEqual({
      name: "Kaos Polos", shortDescription: "Katun", description: "Bahan katun", categorySlug: "kaos", weightGrams: 200, images: { black: url("hitam") }, photos: [],
      variants: [{ sku: "KAOS-POLOS-M-BLACK", size: "m", color: "black", price: 50000, stock: 4 }, { sku: "KAOS-POLOS-L-BLACK", size: "l", color: "black", price: 50000, stock: 0 }],
    });
    expect(page.href).toBe("/products");
  });

  it("mengubah: hanya varian yang berubah dan varian baru yang dikirim", async () => {
    const net = api({ "PUT /api/admin/products/3": {}, "PUT /api/admin/variants/12": {}, "POST /api/admin/products/3/variants": { id: 13 } });
    const s = render(ProductForm, { categories: cats, product: saved() });
    expect(s.field("M").disabled, "ukuran varian tersimpan terkunci").toBe(true);
    fill(s.field("Harga L, Hitam"), "60000");
    await click(s.field("XL"));
    fill(s.field("Harga XL, Hitam"), "70000");
    await click(s.button("Simpan perubahan"));
    expect(net.calls.map((c) => `${c.method} ${c.path}`)).toEqual(["PUT /api/admin/products/3", "PUT /api/admin/variants/12", "POST /api/admin/products/3/variants"]);
    expect(net.calls[1].body).toEqual({ sku: "K-L", price: 60000 });
    expect(net.calls[2].body).toMatchObject({ size: "xl", color: "black", price: 70000, stock: 0 });
    expect(page.href).toBe("/products");
  });

  it("varian baru yang sudah tersimpan tidak dikirim dua kali saat simpan diulang", async () => {
    const VARIANT = "POST /api/admin/products/3/variants";
    let n = 0;
    const net = api({ "PUT /api/admin/products/3": {}, [VARIANT]: (b: any) => (++n === 2 ? fail(409, "sku_taken", "x") : { ...b, id: 100 + n }) });
    const s = render(ProductForm, { categories: cats, product: saved() });
    await click(s.field("XL"));
    await click(s.field("XXL"));
    fill(s.field("Harga XL, Hitam"), "70000");
    fill(s.field("Harga XXL, Hitam"), "80000");
    await click(s.button("Simpan perubahan"));
    expect(s.alert()).toContain("SKU sudah dipakai varian lain.");
    fill(s.field("SKU XXL, Hitam"), "SKU-BARU");
    await click(s.button("Simpan perubahan"));
    expect(net.calls.filter((c) => c.method === "POST").map((c) => c.body.size)).toEqual(["xl", "xxl", "xxl"]);
    expect(page.href).toBe("/products");
  });

  it("menghapus varian: konfirmasi, hapus dari daftar, ukuran terbuka lagi", async () => {
    const PATH = "DELETE /api/admin/variants/12";
    const net = api({ [PATH]: fail(500, "internal_error", "Terjadi kesalahan pada server") });
    const s = render(ProductForm, { categories: cats, product: saved() });
    await click(s.button("Hapus L, Hitam"));
    await answer("Hapus");
    expect(s.alert()).toBe("Terjadi kesalahan pada server");
    expect(s.field("SKU L, Hitam")).toBeTruthy();
    net.routes[PATH] = undefined;
    await click(s.button("Hapus L, Hitam"));
    await answer("Hapus");
    expect(s.buttons("Hapus L, Hitam")).toEqual([]);
    expect(s.field("L").disabled).toBe(false);
  });

  it("tidak bisa disimpan selagi foto diunggah", async () => {
    const wait = deferred<unknown>();
    const net = api({ [CLOUD]: () => wait.promise });
    const s = render(ProductForm, { categories: cats, product: saved() });
    chooseFiles(files()[0], image("a.jpg"));
    await settle();
    expect(s.button("Simpan perubahan").disabled).toBe(true);
    // Tombol simpan di bar atas berada di luar komponen dan tetap bisa mengirim formulir.
    document.querySelector("form")!.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await settle();
    expect(s.alert()).toContain("Tunggu sampai unggahan foto selesai.");
    expect(net.calls.length).toBe(1);
    net.progress(0, 80);
    await settle();
    expect(s.text()).toContain("80%");
    wait.resolve({ secure_url: url("x") });
    await settle();
    expect(s.text()).toContain("✓ ");
    expect(s.button("Simpan perubahan").disabled).toBe(false);
  });

  it("server menolak gambar warna: pesan di bagian foto", async () => {
    api({ "PUT /api/admin/products/3": fail(422, "image_required", "x") });
    const s = render(ProductForm, { categories: cats, product: saved() });
    await click(s.button("Simpan perubahan"));
    expect(s.alert()).toContain("Setiap warna yang dipakai varian harus punya gambar.");
  });
});

describe("VoucherForm", () => {
  const POST = "POST /api/admin/vouchers";
  const isi = (s: ReturnType<typeof render>) => {
    fill(s.field("Kode"), "hemat10");
    fill(s.field("Mulai"), "2030-01-01T00:00");
    fill(s.field("Berakhir"), "2030-02-01T00:00");
  };

  it("periode dan kode wajib", async () => {
    const net = api({});
    const s = render(VoucherForm, {});
    await click(s.button("Buat voucher"));
    expect(s.text()).toContain("Tanggal mulai dan berakhir wajib diisi");
    expect(s.text()).toContain("3 sampai 32 karakter");
    expect(net.calls).toEqual([]);
  });

  it("persen: batas kosong berarti tanpa batas", async () => {
    const net = api({ [POST]: {} });
    const s = render(VoucherForm, {});
    isi(s);
    await click(s.button("Buat voucher"));
    expect(net.calls[0].body).toEqual({
      code: "hemat10", type: "percentage", value: 10, maxDiscount: null, minSubtotal: 0, usageLimit: null, perUserLimit: null, isActive: true,
      startsAt: new Date("2030-01-01T00:00").toISOString(), endsAt: new Date("2030-02-01T00:00").toISOString(),
    });
    expect(page.href).toBe("/vouchers");
  });

  it("nominal: potongan maksimal diabaikan; gratis ongkir: nilainya 0", async () => {
    const net = api({ [POST]: {} });
    const s = render(VoucherForm, {});
    isi(s);
    fill(s.field("Potongan maksimal (Rp)"), "5000");
    fill(s.field("Tipe"), "fixed");
    await settle();
    fill(s.field("Nilai (Rp)"), "25000");
    await click(s.button("Buat voucher"));
    expect(net.calls[0].body).toMatchObject({ type: "fixed", value: 25000, maxDiscount: null });
    const t = render(VoucherForm, {});
    isi(t);
    fill(t.field("Tipe"), "free_shipping");
    await settle();
    await click(t.button("Buat voucher"));
    expect(net.calls[1].body).toMatchObject({ type: "free_shipping", value: 0 });
  });

  it("kode bentrok: pesan di kolom kode", async () => {
    api({ [POST]: fail(409, "code_taken", "x") });
    const s = render(VoucherForm, {});
    isi(s);
    await click(s.button("Buat voucher"));
    expect(s.text()).toContain("Kode voucher sudah dipakai");
  });

  it("mengubah: kode terkunci dan tidak dikirim, pemakaian tampil", async () => {
    const net = api({ "PUT /api/admin/vouchers/8": {} });
    const voucher = { id: 8, code: "HEMAT", type: "percentage", value: 10, maxDiscount: 5000, minSubtotal: 0, startsAt: "2030-01-01T00:00:00Z", endsAt: "2030-02-01T00:00:00Z", usageLimit: 10, perUserLimit: 1, usedCount: 3, isActive: false } as VoucherAdmin;
    const s = render(VoucherForm, { voucher });
    expect(s.field(/^Kode/).disabled).toBe(true);
    expect(s.text()).toContain("3 dari 10 terpakai");
    await click(s.button("Simpan perubahan"));
    expect(net.calls[0].body).not.toHaveProperty("code");
    expect(net.calls[0].body).toMatchObject({ startsAt: "2030-01-01T00:00:00.000Z", isActive: false, usageLimit: 10 });
  });
});

describe("UserForm", () => {
  const POST = "POST /api/admin/users";
  it("memeriksa isian, mengirim satu email, dan menampilkan penolakan Clerk", async () => {
    const net = api({ [POST]: fail(400, "user_rejected", "Ditolak penyedia identitas: email sudah dipakai") });
    const s = render(UserForm, {});
    await click(s.button("Buat user"));
    expect(document.querySelectorAll(".field-error").length).toBe(5);
    expect(net.calls).toEqual([]);
    for (const [k, v] of [["Nama depan", " Budi "], ["Nama belakang", "Santoso"], ["Username", "budi_s"], ["Email", "budi@example.com"], ["Password", "contoh-uji-1"]]) fill(s.field(k), v);
    await click(s.button("Buat user"));
    expect(net.calls[0].body).toEqual({ firstName: "Budi", lastName: "Santoso", username: "budi_s", emailAddress: ["budi@example.com"], password: "contoh-uji-1" });
    expect(s.alert()).toContain("email sudah dipakai");
    net.routes[POST] = {};
    await click(s.button("Buat user"));
    expect(page.href).toBe("/users");
  });
});

describe("BannerForm", () => {
  const products = [{ id: 7, name: "Kaos" }];

  it("kolom mengikuti letak yang dipilih", async () => {
    const s = render(BannerForm, { products });
    expect(s.text()).not.toContain("Isi");
    await click(s.button("Buat banner"));
    expect(document.querySelector(".field-error")).toBeTruthy();
    fill(s.field(/^Letak/), "announcement");
    await settle();
    expect(s.field(/^Teks/)).toBeTruthy();
    expect(files()).toEqual([]);
    fill(s.field(/^Letak/), "gallery");
    await settle();
    expect(files().length).toBe(1);
  });

  it("membuat banner dengan produk", async () => {
    const net = api({ "POST /api/admin/banners": {} });
    const s = render(BannerForm, { products, initialSlot: "gallery" });
    fill(s.field("URL gambar"), url("a"));
    fill(s.field(/^Keterangan gambar/), "Gaya santai");
    const select = document.querySelectorAll("select")[1];
    select.selectedIndex = 1;
    fill(select, select.value);
    await click(s.button("Buat banner"));
    expect(net.calls[0].body).toMatchObject({ slot: "gallery", imageUrl: url("a"), imageAlt: "Gaya santai", productId: 7, isActive: true });
    expect(page.href).toBe("/banners");
  });

  it("mengubah banner; penolakan server tampil", async () => {
    const PUT = "PUT /api/admin/banners/5";
    const net = api({ [PUT]: fail(400, "validation_error", "linkUrl: tautan harus diawali / atau https://") });
    const banner = { id: 5, slot: "announcement", heading: "", label: "", title: "Gratis ongkir", body: "", imageUrl: "", image2Url: "", imageAlt: "", buttonLabel: "", linkUrl: "", button2Label: "", link2Url: "", product: null, sortOrder: 2, isActive: true } as Banner;
    const s = render(BannerForm, { banner, products });
    await click(s.button("Simpan perubahan"));
    expect(net.calls[0].body).toMatchObject({ title: "Gratis ongkir", sortOrder: 2, productId: null });
    expect(net.calls[0].body).not.toHaveProperty("id");
    expect(s.alert()).toContain("tautan harus diawali");
    net.routes[PUT] = {};
    await click(s.button("Simpan perubahan"));
    expect(page.href).toBe("/banners");
  });
});

describe("OrdersChart", () => {
  it("grafik dan tabel pembaca layar memuat angka yang sama", async () => {
    vi.stubGlobal("matchMedia", () => ({ matches: true }));
    const s = render(OrdersChart, { points: [{ month: "2030-01", total: 5, successful: 3 }, { month: "2030-02", total: 2, successful: 2 }] });
    await settle();
    const { data, options } = chart.made[0];
    expect(data.labels).toEqual(["Jan", "Feb"]);
    expect(data.datasets.map((d: any) => d.data)).toEqual([[3, 2], [2, 0]]);
    expect(options.animation, "gerak dikurangi").toBe(false);
    expect(s.text()).toContain("Jan 3 5 Feb 2 2");
  });
});

describe("ProductForm: promo", () => {
  const product = { id: 3, name: "Kaos", shortDescription: "K", description: "D", categorySlug: "kaos", weightGrams: 200, images: { black: "https://res.cloudinary.com/demo/image/upload/a.jpg" }, photos: [],
    variants: [{ id: 11, sku: "K-M", size: "m", color: "black", price: 100000, stock: 4 }], sale: { percent: 10, startsAt: "2030-01-01T00:00:00Z", endsAt: "2030-02-01T00:00:00Z" } } as unknown as ProductDetail;
  const cats = [{ id: 1, name: "Kaos", slug: "kaos" }] as Category[];
  const PUT = "PUT /api/admin/products/3";

  it("tidak disentuh: sale tidak dikirim", async () => {
    const net = api({ [PUT]: {} });
    const s = render(ProductForm, { categories: cats, product });
    await click(s.button("Simpan perubahan"));
    expect("sale" in net.calls[0].body).toBe(false);
  });

  it("persen dikosongkan: sale null", async () => {
    const net = api({ [PUT]: {} });
    const s = render(ProductForm, { categories: cats, product });
    fill(s.field("Potongan (persen)"), "");
    await settle();
    await click(s.button("Simpan perubahan"));
    expect(net.calls[0].body.sale).toBeNull();
  });

  it("diisi: waktu WIB dikirim sebagai UTC, contoh harga tampil", async () => {
    const net = api({ [PUT]: {} });
    const s = render(ProductForm, { categories: cats, product });
    fill(s.field("Potongan (persen)"), "25");
    fill(s.field("Mulai (WIB)"), "2030-12-25T07:00");
    fill(s.field("Selesai (WIB)"), "2030-12-26T07:00");
    await settle();
    expect(s.text()).toContain("Rp 75.000");
    await click(s.button("Simpan perubahan"));
    expect(net.calls[0].body.sale).toEqual({ percent: 25, startsAt: "2030-12-25T00:00:00.000Z", endsAt: "2030-12-26T00:00:00.000Z" });
  });
});
