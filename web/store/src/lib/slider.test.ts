import { expect, it } from "vitest";
import { fillSlides, isWrapping, shortestDelta, slidePosition } from "./slider";

it("slide diulang sampai minimal 13; satu foto dibiarkan", () => {
  expect(fillSlides([1, 2, 3])).toHaveLength(15);
  expect(fillSlides([1, 2, 3, 4, 5])).toHaveLength(15);
  expect(fillSlides([1, 2]).slice(0, 4)).toEqual([1, 2, 1, 2]);
  expect(fillSlides([1])).toEqual([1]);
});

it("maju: foto berikutnya datang dari kanan", () => {
  expect(slidePosition(1, 0, 15)).toBe(1);
  expect(slidePosition(1, 1, 15)).toBe(0);
  expect(slidePosition(0, 1, 15)).toBe(-1);
});

it.each([14, 15, 18])("%i slide: tiap langkah menggeser satu posisi, pindah ujung hanya di luar layar", (n) => {
  for (let step = -n; step < 2 * n; step++) {
    const positions = Array.from({ length: n }, (_, i) => slidePosition(i, step, n));
    expect(new Set(positions).size).toBe(n);
    for (const dir of [1, -1] as const) {
      for (let i = 0; i < n; i++) {
        const before = slidePosition(i, step - dir, n);
        const jumped = before - dir !== positions[i];
        expect(isWrapping(positions[i], n, dir)).toBe(jumped);
        if (jumped) expect(Math.min(Math.abs(before), Math.abs(positions[i]))).toBeGreaterThanOrEqual(6);
      }
    }
  }
});

it("titik memilih arah terdekat", () => {
  expect(shortestDelta(0, 1, 5)).toBe(1);
  expect(shortestDelta(0, 4, 5)).toBe(-1);
  expect(shortestDelta(7, 2, 5)).toBe(0);
});
