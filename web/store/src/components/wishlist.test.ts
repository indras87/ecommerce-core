// @vitest-environment happy-dom
import { describe, expect, it } from "vitest";
import { api, click, fail, page, render } from "../test/render";
import WishlistButton from "./WishlistButton.svelte";

const PUT = "PUT /api/wishlist/5";
const DEL = "DELETE /api/wishlist/5";

describe("WishlistButton", () => {
  it("tamu diarahkan ke halaman masuk tanpa memanggil API", async () => {
    const net = api({});
    const s = render(WishlistButton, { productId: 5 });
    await click(s.button("Simpan ke wishlist"));
    expect(page.href).toBe("/sign-in?redirect_url=%2Fproducts%2F5");
    expect(net.calls).toEqual([]);
  });

  it("menyimpan lalu menghapus", async () => {
    const net = api({ [PUT]: undefined, [DEL]: undefined });
    const s = render(WishlistButton, { productId: 5, signedIn: true });
    await click(s.button("Simpan ke wishlist"));
    expect(s.button("Tersimpan di wishlist").getAttribute("aria-pressed")).toBe("true");
    await click(s.button("Tersimpan di wishlist"));
    expect(net.calls.map((c) => c.method)).toEqual(["PUT", "DELETE"]);
  });

  it("gagal: ikon kembali dan pesan tampil", async () => {
    api({ [PUT]: fail(409, "wishlist_full", "Wishlist sudah penuh (200 produk)") });
    const s = render(WishlistButton, { productId: 5, signedIn: true });
    await click(s.button("Simpan ke wishlist"));
    expect(s.button("Simpan ke wishlist").getAttribute("aria-pressed")).toBe("false");
    expect(s.alert()).toContain("penuh");
  });
});
