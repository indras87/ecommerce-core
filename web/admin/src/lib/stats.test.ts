import { expect, test } from "vitest";
import { arcs, average, change, compactRupiah, trend } from "./stats";

test("change: naik, turun, dan tanpa pembanding", () => {
  expect(change({ value: 112, previous: 100 })).toBe(12);
  expect(change({ value: 95, previous: 100 })).toBe(-5);
  expect(change({ value: 5, previous: 0 })).toBeNull();
});

test("average: hari tanpa order tidak membagi dengan nol", () => {
  const revenue = { value: 300, previous: 0, daily: [0, 300] };
  const orders = { value: 2, previous: 0, daily: [0, 2] };
  expect(average(revenue, orders)).toEqual({ value: 150, previous: 0, daily: [0, 150] });
});

test("trend: nilai terbesar di atas, semua nol rata di bawah", () => {
  expect(trend([0, 10], 100, 40)).toEqual([[5, 35], [95, 5]]);
  expect(trend([0, 0], 100, 40).every(([, y]) => y === 35)).toBe(true);
});

test("arcs: menyambung dan berjumlah 100", () => {
  expect(arcs([3, 1])).toEqual([{ length: 75, start: 0 }, { length: 25, start: 75 }]);
  expect(arcs([])).toEqual([]);
});

test("compactRupiah memakai singkatan Indonesia", () => {
  expect(compactRupiah(48_600_000).replace(/\s/g, " ")).toBe("Rp 48,6 jt");
});
