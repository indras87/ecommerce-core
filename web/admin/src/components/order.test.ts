// @vitest-environment happy-dom
import { describe, expect, it, vi } from "vitest";
import { api, click, fail, fill, page, render, settle } from "../test/render";
import OrderActions from "./OrderActions.svelte";
import RefundForm from "./RefundForm.svelte";
import ReturnActions from "./ReturnActions.svelte";
import StockAdjust from "./StockAdjust.svelte";

const items = [{ id: 1, name: "Kaos", size: "m", color: "black", quantity: 2 }, { id: 2, name: "Topi", size: "l", color: "red", quantity: 1 }];
const order = (extra = {}) => ({ id: 9, status: "paid", shipmentStatus: null, refundableAmount: 115000, items, ...extra });
const names = (s: ReturnType<typeof render>) => s.buttons(/./).map((b) => b.textContent!.trim());
/** Menjawab dialog konfirmasi yang sedang terbuka. */
const answer = async (label: string) => {
  const b = [...document.querySelectorAll<HTMLButtonElement>("dialog button")].find((x) => x.textContent === label);
  if (!b) throw new Error(`dialog tidak punya tombol ${label}`);
  b.closest("dialog")!.close(b.value);
  await settle();
};

describe("OrderActions", () => {
  it.each([
    ["dibayar", {}, false, ["Buat pengiriman", "Refund", "Batalkan & refund"]],
    ["dikirim", { status: "shipped", shipmentStatus: "in_transit" }, true, ["Simulasikan status berikutnya", "Refund"]],
    ["dikirim, tanpa simulator", { status: "shipped", shipmentStatus: "in_transit" }, false, ["Refund"]],
    ["diterima", { status: "delivered", shipmentStatus: "delivered" }, true, ["Refund"]],
    ["sudah direfund semua", { status: "delivered", shipmentStatus: "delivered", refundableAmount: 0 }, false, []],
    ["menunggu pembayaran", { status: "pending_payment" }, false, []],
    ["dibatalkan", { status: "cancelled" }, false, []],
  ])("status %s: hanya aksi yang boleh", (_, extra, showSimulate, want) => {
    expect(names(render(OrderActions, { order: order(extra), showSimulate }))).toEqual(want);
  });

  it("membuat pengiriman lalu memuat ulang; penolakan server tampil", async () => {
    const PATH = "POST /api/admin/orders/9/shipment";
    const net = api({ [PATH]: fail(409, "shipment_exists", "Order ini sudah memiliki pengiriman") });
    const s = render(OrderActions, { order: order() });
    await click(s.button("Buat pengiriman"));
    expect(s.alert()).toBe("Order ini sudah memiliki pengiriman");
    expect(page.reload).not.toHaveBeenCalled();
    net.routes[PATH] = () => { throw new TypeError("offline"); };
    await click(s.button("Buat pengiriman"));
    expect(s.alert()).toBe("Gagal memproses. Coba lagi nanti.");
    net.routes[PATH] = {};
    await click(s.button("Buat pengiriman"));
    expect(page.reload).toHaveBeenCalledOnce();
    expect(net.calls[0].token).toBe("Bearer token-uji");
  });

  it("simulasi status memanggil simulate-next", async () => {
    const net = api({ "POST /api/admin/orders/9/shipment/simulate-next": { status: "delivered" } });
    const s = render(OrderActions, { order: order({ status: "shipped", shipmentStatus: "in_transit" }), showSimulate: true });
    await click(s.button("Simulasikan status berikutnya"));
    expect(net.calls.length).toBe(1);
  });

  it("batalkan & refund: alasan wajib, lalu konfirmasi, baru dikirim", async () => {
    const net = api({ "POST /api/admin/orders/9/cancel-refund": {} });
    const s = render(OrderActions, { order: order() });
    await click(s.button("Batalkan & refund"));
    await click(s.button("Batalkan & refund"));
    expect(s.alert()).toBe("Alasan harus 3 sampai 500 karakter");
    expect(document.querySelector("dialog")).toBeNull();
    fill(s.field("Alasan pembatalan"), "  Stok habis ");
    await click(s.button("Batalkan & refund"));
    expect(document.querySelector("dialog")!.textContent).toMatch(/Dana Rp\s115\.000 dikembalikan penuh/);
    await answer("Batal");
    expect(net.calls).toEqual([]);
    await click(s.button("Batalkan & refund"));
    await answer("Batalkan order");
    expect(net.calls[0].body).toEqual({ reason: "Stok habis" });
    expect(page.reload).toHaveBeenCalledOnce();
  });

  it("formulir refund bisa dibuka dan ditutup", async () => {
    const s = render(OrderActions, { order: order() });
    await click(s.button("Refund"));
    expect(s.text()).toContain("Maksimal Rp 115.000");
    await click(s.button("Batal"));
    expect(s.text()).not.toContain("Maksimal Rp 115.000");
  });
});

describe("RefundForm", () => {
  const PATH = "POST /api/admin/orders/9/refunds";
  const open = (routes: Parameters<typeof api>[0]) => {
    const net = api(routes);
    return { net, s: render(RefundForm, { orderId: 9, refundableAmount: 115000, items, onclose: vi.fn() }) };
  };

  it("menolak jumlah, alasan, dan restock yang salah sebelum memanggil API", async () => {
    const { s, net } = open({});
    fill(s.field("Jumlah (Rp)"), "115001");
    await click(s.button("Buat refund"));
    for (const t of ["Jumlah harus 1 sampai 115000", "Alasan harus 3 sampai 500 karakter"]) expect(s.text()).toContain(t);
    fill(s.field("Jumlah (Rp)"), "1000");
    fill(s.field("Alasan"), "Barang cacat");
    fill(s.field("Jumlah Kaos yang dikembalikan ke stok"), "3"); // lebih dari yang dibeli: ditahan browser lewat max
    await click(s.button("Buat refund"));
    expect(net.calls).toEqual([]);
  });

  it("mengirim hanya barang yang di-restock; gagal lalu bisa diulang", async () => {
    const { s, net } = open({ [PATH]: fail(422, "refund_exceeds_remaining", "Jumlah refund melebihi sisa") });
    fill(s.field("Jumlah (Rp)"), "50000");
    fill(s.field("Alasan"), " Barang cacat ");
    fill(s.field("Jumlah Kaos yang dikembalikan ke stok"), "1");
    await click(s.button("Buat refund"));
    expect(net.calls[0].body).toEqual({ amount: 50000, reason: "Barang cacat", restockItems: [{ orderItemId: 1, quantity: 1 }] });
    expect(s.alert()).toBe("Jumlah refund melebihi sisa");
    net.routes[PATH] = {};
    await click(s.button("Buat refund"));
    expect(page.reload).toHaveBeenCalledOnce();
  });
});

describe("ReturnActions", () => {
  const open = (status: string, routes: Parameters<typeof api>[0] = {}, props = {}) => {
    const net = api(routes);
    return { net, s: render(ReturnActions, { returnRequest: { id: 4, status, items }, suggestedRefund: 90000, refundable: 80000, ...props }) };
  };
  const path = (p: string) => `POST /api/admin/returns/4/${p}`;

  it("setujui tanpa catatan, tolak wajib dengan catatan", async () => {
    const { s, net } = open("requested", { [path("approve")]: {}, [path("reject")]: {} });
    await click(s.button("Tolak"));
    expect(s.alert()).toBe("Catatan penolakan wajib, minimal 3 karakter");
    expect(net.calls).toEqual([]);
    await click(s.button("Setujui"));
    expect(net.calls[0].body).toEqual({ note: "" });
  });

  it("tolak dengan catatan", async () => {
    const { s, net } = open("requested", { [path("reject")]: {} });
    fill(s.field("Catatan (wajib untuk menolak)"), " Sudah dipakai ");
    await click(s.button("Tolak"));
    expect(net.calls[0].body).toEqual({ note: "Sudah dipakai" });
    expect(page.reload).toHaveBeenCalledOnce();
  });

  it("terima barang: keputusan stok untuk setiap barang", async () => {
    const { s, net } = open("shipped_back", { [path("receive")]: {} });
    await click(s.field(/^Topi/));
    await click(s.button("Tandai diterima"));
    expect(net.calls[0].body).toEqual({ items: [{ returnItemId: 1, restock: true }, { returnItemId: 2, restock: false }] });
  });

  it("refund retur: saran tidak melebihi sisa, alasan opsional", async () => {
    const { s, net } = open("received", { [path("refund")]: {} });
    expect(s.field("Jumlah (Rp)").value).toBe("80000");
    for (const [n, reason, want] of [["80001", "", "Jumlah refund harus 1 sampai 80000"], ["0", "", "Jumlah refund harus 1 sampai 80000"], ["100", "ab", "Alasan harus 3 sampai 500 karakter"]]) {
      fill(s.field("Jumlah (Rp)"), n);
      fill(s.field("Alasan (opsional)"), reason);
      await click(s.button("Buat refund"));
      expect(s.alert()).toBe(want);
    }
    expect(net.calls).toEqual([]);
    fill(s.field("Alasan (opsional)"), "");
    await click(s.button("Buat refund"));
    expect(net.calls[0].body).toEqual({ amount: 100 });
  });

  it("disetujui: menunggu pelanggan; status akhir: tanpa aksi", () => {
    expect(open("approved").s.text()).toContain("Menunggu barang");
    for (const st of ["refunded", "rejected", "cancelled"]) expect(open(st).s.text()).toBe("");
  });

  it("penolakan server tampil", async () => {
    const { s } = open("requested", { [path("approve")]: fail(409, "invalid_return_state", "Status retur tidak mengizinkan aksi ini") });
    await click(s.button("Setujui"));
    expect(s.alert()).toBe("Status retur tidak mengizinkan aksi ini");
    expect(s.button("Setujui").disabled).toBe(false);
  });
});

describe("StockAdjust", () => {
  const PATH = "POST /api/admin/inventory/variants/5/adjust";
  it("memeriksa isian, mengirim, dan menjelaskan stok negatif", async () => {
    const net = api({ [PATH]: fail(409, "insufficient_stock", "x") });
    const s = render(StockAdjust, { variantId: 5 });
    const b = s.button("Sesuaikan stok");
    for (const v of ["", "0", "1.5"]) {
      fill(s.field("Perubahan (+/−)"), v);
      await click(b);
      expect(s.alert(), v).toBe("Perubahan harus bilangan bulat bukan nol");
    }
    fill(s.field("Perubahan (+/−)"), "-5");
    await click(b);
    expect(s.alert()).toBe("Catatan harus 3 sampai 255 karakter");
    expect(net.calls).toEqual([]);
    fill(s.field("Catatan"), " Rusak ");
    await click(b);
    expect(net.calls[0].body).toEqual({ delta: -5, note: "Rusak" });
    expect(s.alert()).toBe("Stok tidak boleh negatif");
    net.routes[PATH] = {};
    await click(b);
    expect(page.reload).toHaveBeenCalledOnce();
  });
});
