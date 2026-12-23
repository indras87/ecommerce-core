const wrap = (d: number, count: number) => {
  const m = ((d % count) + count) % count;
  return m > count / 2 ? m - count : m;
};

/** Minimal 13 slide, supaya slide yang pindah ujung selalu di luar layar, juga di monitor sangat lebar. */
export function fillSlides<T>(items: T[]): T[] {
  if (items.length < 2) return items;
  return Array.from({ length: Math.ceil(13 / items.length) }, () => items).flat();
}

/** Letak slide dari tengah: 0 di tengah, -1 di kiri, 1 di kanan. Langkah maju menggeser semuanya ke kiri. */
export const slidePosition = (slide: number, step: number, count: number): number => wrap(slide - step, count);

/** Slide yang baru pindah dari satu ujung ke ujung lain; harus lompat tanpa animasi. */
export const isWrapping = (position: number, count: number, direction: 1 | -1): boolean => count > 1 && wrap(position + direction, count) !== position + direction;

/** Jarak terpendek (bisa mundur) dari foto aktif ke foto yang dipilih. */
export const shortestDelta = (from: number, to: number, count: number): number => wrap(to - from, count);
