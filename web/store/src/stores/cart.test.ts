import { describe, expect, it } from "vitest";
import { addItem, count, decodeCart, removeItem, setQuantity, subtotal, type CartLine } from "./cart";

const line = (variantId: number, quantity: number, price = 1000): CartLine => ({
  variantId, quantity, price, name: "Kaos", sku: `SKU${variantId}`, size: "m", color: "black", image: "",
});

describe("cart", () => {
  it("menggabungkan varian yang sama", () => {
    const out = addItem([line(1, 2)], line(1, 3));
    expect(out).toHaveLength(1);
    expect(out[0].quantity).toBe(5);
    expect(addItem([line(1, 2)], line(2, 1))).toHaveLength(2);
  });

  it("batas quantity 20", () => {
    expect(addItem([line(1, 18)], line(1, 5))[0].quantity).toBe(20);
    expect(addItem([], line(1, 50))[0].quantity).toBe(20);
  });

  it("tidak melebihi stok", () => {
    expect(addItem([line(1, 2)], line(1, 5), 4)[0].quantity).toBe(4);
    expect(addItem([], line(1, 5), 3)[0].quantity).toBe(3);
    expect(addItem([], line(1, 1), 0)).toEqual([]);
  });

  it("quantity 0 atau negatif menghapus", () => {
    expect(setQuantity([line(1, 2), line(2, 1)], 1, 0)).toEqual([line(2, 1)]);
    expect(setQuantity([line(1, 2)], 1, -1)).toEqual([]);
    expect(setQuantity([line(1, 2)], 1, 7)[0].quantity).toBe(7);
    expect(setQuantity([line(1, 2)], 1, 99)[0].quantity).toBe(20);
  });

  it("removeItem, subtotal, count", () => {
    const lines = [line(1, 2, 99000), line(2, 1, 119000)];
    expect(subtotal(lines)).toBe(317000);
    expect(count(lines)).toBe(3);
    expect(removeItem(lines, 1)).toEqual([lines[1]]);
    expect(subtotal([])).toBe(0);
  });

  it("decode data rusak kembali ke []", () => {
    expect(decodeCart("bukan json")).toEqual([]);
    expect(decodeCart('{"a":1}')).toEqual([]);
    expect(decodeCart('[{"variantId":"x"}]')).toEqual([]);
    expect(decodeCart(JSON.stringify([line(1, 2)]))).toEqual([line(1, 2)]);
  });
});
