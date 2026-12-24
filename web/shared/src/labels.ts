import type { Color } from "./types";

const COLOR_LABELS: Record<Color, string> = {
  blue: "Biru", green: "Hijau", red: "Merah", yellow: "Kuning", purple: "Ungu", orange: "Oranye",
  pink: "Merah muda", brown: "Cokelat", gray: "Abu-abu", black: "Hitam", white: "Putih",
};

export const colorLabel = (color: string): string => COLOR_LABELS[color as Color] ?? color;

/** "L, Putih" untuk baris barang. */
export const variantLabel = (v: { size: string; color: string }) => `${v.size.toUpperCase()}, ${colorLabel(v.color)}`;
