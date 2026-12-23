import { expect, it } from "vitest";
import { itemCount, paidInfo } from "./receipt";

const created = { type: "order_created", data: {}, createdAt: "2026-01-01T00:00:00Z" };

it("data pembayaran diambil dari riwayat", () => {
  const paid = { type: "payment_paid", data: { reference: "PAY-1", method: "QRIS", amount: 1 }, createdAt: "2026-01-01T00:05:00Z" };
  expect(paidInfo({ createdAt: created.createdAt, events: [created, paid] })).toEqual({ paidAt: paid.createdAt, reference: "PAY-1", method: "QRIS" });
});

it("pesanan lama tanpa metode atau tanpa catatan tetap punya waktu", () => {
  expect(paidInfo({ createdAt: created.createdAt, events: [created] })).toEqual({ paidAt: created.createdAt, reference: "", method: "" });
  expect(paidInfo({ createdAt: "x", events: [{ type: "payment_paid", data: { method: 5 }, createdAt: "y" }] })).toEqual({ paidAt: "y", reference: "", method: "" });
});

it("jumlah barang", () => {
  expect(itemCount({ items: [{ quantity: 2 }, { quantity: 3 }] as never })).toBe(5);
});
