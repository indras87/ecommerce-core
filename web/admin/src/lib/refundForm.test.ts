import { describe, expect, it } from "vitest";
import { validReason, validateRefund, type RefundOrder } from "./refundForm";

const order: RefundOrder = { refundableAmount: 100000, items: [{ id: 1, quantity: 2 }, { id: 2, quantity: 1 }] };
const ok = { amount: 50000, reason: "Barang cacat", restock: [] };

describe("validateRefund", () => {
  it("input valid tanpa error", () => {
    expect(validateRefund(ok, order)).toEqual({});
    expect(validateRefund({ ...ok, amount: 100000, restock: [{ orderItemId: 1, quantity: 2 }] }, order)).toEqual({});
  });

  it("jumlah 1..refundableAmount dan bilangan bulat", () => {
    for (const amount of [0, -1, 100001, 1.5]) expect(validateRefund({ ...ok, amount }, order).amount).toBeTruthy();
    expect(validateRefund({ ...ok, amount: 1 }, order)).toEqual({});
    expect(validateRefund({ ...ok, amount: 1 }, { ...order, refundableAmount: 0 }).amount).toBeTruthy();
  });

  it("alasan 3-500 karakter setelah trim", () => {
    expect(validateRefund({ ...ok, reason: " ab " }, order).reason).toBeTruthy();
    expect(validateRefund({ ...ok, reason: "x".repeat(501) }, order).reason).toBeTruthy();
    expect(validateRefund({ ...ok, reason: "x".repeat(500) }, order)).toEqual({});
  });

  it("restock per item 1..jumlah dibeli", () => {
    expect(validateRefund({ ...ok, restock: [{ orderItemId: 2, quantity: 2 }] }, order)["restock:2"]).toBeTruthy();
    expect(validateRefund({ ...ok, restock: [{ orderItemId: 1, quantity: 0 }] }, order)["restock:1"]).toBeTruthy();
    expect(validateRefund({ ...ok, restock: [{ orderItemId: 9, quantity: 1 }] }, order)["restock:9"]).toBeTruthy();
  });
});

describe("validReason", () => {
  it("3-500 karakter", () => {
    expect(validReason("ab")).toBe(false);
    expect(validReason("abc")).toBe(true);
    expect(validReason("x".repeat(501))).toBe(false);
  });
});
