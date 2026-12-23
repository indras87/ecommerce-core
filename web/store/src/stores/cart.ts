import { persistentAtom } from "@nanostores/persistent";
import { atom } from "nanostores";

export type CartLine = {
  variantId: number;
  quantity: number;
  name: string;
  sku: string;
  size: string;
  color: string;
  image: string;
  price: number;
};

export const MAX_QUANTITY = 20;

const clamp = (q: number, max?: number) => Math.min(q, MAX_QUANTITY, max ?? Infinity);

/** Gabungkan varian yang sama; jumlah dibatasi 20 dan stok (`max`) bila diketahui. */
export function addItem(lines: CartLine[], item: CartLine, max?: number): CartLine[] {
  const i = lines.findIndex((l) => l.variantId === item.variantId);
  if (i < 0) return clamp(item.quantity, max) >= 1 ? [...lines, { ...item, quantity: clamp(item.quantity, max) }] : lines;
  return lines.map((l, j) => (j === i ? { ...l, ...item, quantity: clamp(l.quantity + item.quantity, max) } : l));
}

export function setQuantity(lines: CartLine[], variantId: number, q: number): CartLine[] {
  if (!(q > 0)) return removeItem(lines, variantId);
  return lines.map((l) => (l.variantId === variantId ? { ...l, quantity: clamp(Math.floor(q)) } : l));
}

export function removeItem(lines: CartLine[], variantId: number): CartLine[] {
  return lines.filter((l) => l.variantId !== variantId);
}

export function clear(): CartLine[] {
  return [];
}

export function subtotal(lines: CartLine[]): number {
  return lines.reduce((sum, l) => sum + l.price * l.quantity, 0);
}

export function count(lines: CartLine[]): number {
  return lines.reduce((sum, l) => sum + l.quantity, 0);
}

const isLine = (l: unknown): l is CartLine => {
  const x = l as CartLine;
  return !!x && Number.isInteger(x.variantId) && Number.isInteger(x.quantity) && x.quantity >= 1 && typeof x.price === "number";
};

/** Data localStorage yang rusak atau bentuknya salah menjadi keranjang kosong. */
export function decodeCart(s: string): CartLine[] {
  try {
    const v = JSON.parse(s);
    return Array.isArray(v) && v.every(isLine) ? v : [];
  } catch {
    return [];
  }
}

export const cart = persistentAtom<CartLine[]>("cart", [], { encode: JSON.stringify, decode: decodeCart });

/** Barang yang sedang terbang ke ikon keranjang; angka di ikon menunggu sampai mendarat. */
export const inFlight = atom(0);

export const addToCart = (item: CartLine, max?: number) => cart.set(addItem(cart.get(), item, max));
export const updateQuantity = (variantId: number, q: number) => cart.set(setQuantity(cart.get(), variantId, q));
export const removeFromCart = (variantId: number) => cart.set(removeItem(cart.get(), variantId));
export const clearCart = () => cart.set(clear());
