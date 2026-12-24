// @vitest-environment happy-dom
import { describe, expect, it } from "vitest";
import { reviewStatus } from "../lib/labels";
import { api, click, deferred, fail, fill, page, render, settle } from "../test/render";
import ReviewReply from "./ReviewReply.svelte";
import ReviewVisibility from "./ReviewVisibility.svelte";

const REPLY = "PUT /api/admin/reviews/4/reply";
const answer = async (label: string) => {
  const b = [...document.querySelectorAll<HTMLButtonElement>("dialog button")].find((x) => x.textContent === label);
  if (!b) throw new Error(`dialog tidak punya tombol ${label}`);
  b.closest("dialog")!.close(b.value);
  await settle();
};

describe("ReviewReply", () => {
  it("balasan baru: tombol mati selama kosong, dikirim tanpa spasi pinggir", async () => {
    const fake = api({ [REPLY]: {} });
    const s = render(ReviewReply, { id: 4, reply: "" });
    expect(s.button("Kirim balasan").disabled).toBe(true);
    fill(s.field("Balasan"), "  Terima kasih ");
    await settle();
    await click(s.button("Kirim balasan"));
    expect(fake.calls).toEqual([{ method: "PUT", path: "/api/admin/reviews/4/reply", token: "Bearer token-uji", body: { reply: "Terima kasih" } }]);
    expect(page.reload).toHaveBeenCalledOnce();
  });

  it("mengubah dan menghapus balasan", async () => {
    const fake = api({ [REPLY]: {} });
    const s = render(ReviewReply, { id: 4, reply: "Lama" });
    expect(s.button("Simpan balasan").disabled).toBe(true);
    fill(s.field("Balasan"), " ");
    await settle();
    await click(s.button("Hapus balasan"));
    expect(fake.calls[0].body).toEqual({ reply: "" });
  });

  it("gagal: pesan server tampil dan tulisan tetap ada", async () => {
    api({ [REPLY]: () => fail(400, "invalid", "Balasan terlalu panjang") });
    const s = render(ReviewReply, { id: 4, reply: "" });
    fill(s.field("Balasan"), "Halo");
    await settle();
    await click(s.button("Kirim balasan"));
    expect(s.alert()).toBe("Balasan terlalu panjang");
    expect(s.field("Balasan").value).toBe("Halo");
    expect(page.reload).not.toHaveBeenCalled();
  });

  it("klik dua kali hanya mengirim sekali", async () => {
    const wait = deferred<object>();
    const fake = api({ [REPLY]: () => wait.promise });
    const s = render(ReviewReply, { id: 4, reply: "" });
    fill(s.field("Balasan"), "Halo");
    await settle();
    await click(s.button("Kirim balasan"));
    await click(s.button("Menyimpan…"));
    wait.resolve({});
    await settle();
    expect(fake.calls).toHaveLength(1);
  });
});

describe("ReviewVisibility", () => {
  const visible = { id: 4, hidden: false, editedWhileHidden: false };

  it("menyembunyikan butuh konfirmasi", async () => {
    const fake = api({ "POST /api/admin/reviews/4/hide": {} });
    const s = render(ReviewVisibility, visible);
    await click(s.button("Sembunyikan ulasan"));
    await answer("Batal");
    expect(fake.calls).toEqual([]);
    await click(s.button("Sembunyikan ulasan"));
    await answer("Sembunyikan");
    expect(fake.calls.map((c) => c.path)).toEqual(["/api/admin/reviews/4/hide"]);
    expect(page.reload).toHaveBeenCalledOnce();
  });

  it("menampilkan lagi langsung jalan; perubahan pembeli diberi tahu", async () => {
    const fake = api({ "POST /api/admin/reviews/4/show": {} });
    const s = render(ReviewVisibility, { ...visible, hidden: true, editedWhileHidden: true });
    expect(s.text()).toContain("Pembeli sudah mengubah ulasan ini.");
    await click(s.button("Tampilkan lagi"));
    expect(fake.calls.map((c) => c.path)).toEqual(["/api/admin/reviews/4/show"]);
  });

  it("gagal: pesan tampil dan tombol bisa dipakai lagi", async () => {
    api({ "POST /api/admin/reviews/4/show": () => fail(404, "not_found", "Ulasan tidak ditemukan") });
    const s = render(ReviewVisibility, { ...visible, hidden: true });
    await click(s.button("Tampilkan lagi"));
    expect(s.alert()).toBe("Ulasan tidak ditemukan");
    expect(s.button("Tampilkan lagi").disabled).toBe(false);
  });
});

it("status ulasan: tersembunyi didahulukan dari dibalas", () => {
  expect([reviewStatus({ hidden: true, replied: true }), reviewStatus({ hidden: false, replied: true }), reviewStatus({ hidden: false, replied: false })].map((r) => r.label)).toEqual(["Disembunyikan", "Dibalas", "Belum dibalas"]);
});
