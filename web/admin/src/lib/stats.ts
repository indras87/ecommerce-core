import type { DashboardMetric } from "@core/shared";

/** Persentase perubahan terhadap periode sebelumnya; null bila belum ada pembanding. */
export const change = ({ value, previous }: Pick<DashboardMetric, "value" | "previous">): number | null =>
  previous > 0 ? Math.round(((value - previous) / previous) * 100) : null;

/** Rata-rata nilai per order untuk tiap angka penjualan. Hari tanpa order bernilai 0. */
export function average(revenue: DashboardMetric, orders: DashboardMetric): DashboardMetric {
  const div = (a: number, b: number) => (b ? Math.round(a / b) : 0);
  return { value: div(revenue.value, orders.value), previous: div(revenue.previous, orders.previous), daily: revenue.daily.map((v, i) => div(v, orders.daily[i])) };
}

/** Titik-titik garis tren di dalam kotak w × h, dengan ruang untuk titik akhir. */
export function trend(daily: number[], w: number, h: number): [number, number][] {
  const max = Math.max(...daily);
  const pad = 5;
  return daily.map((v, i) => [pad + (i * (w - 2 * pad)) / Math.max(1, daily.length - 1), h - pad - (max ? (v / max) * (h - 2 * pad) : 0)]);
}

/** Bagian lingkaran untuk donat: panjang busur dan awalnya, dalam persen keliling. */
export function arcs(values: number[]): { length: number; start: number }[] {
  const total = values.reduce((a, b) => a + b, 0);
  let start = 0;
  return values.map((v) => {
    const length = total ? (v / total) * 100 : 0;
    const arc = { length, start };
    start += length;
    return arc;
  });
}

const compact = new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", notation: "compact", maximumFractionDigits: 1 });
/** "Rp 48,6 jt" untuk angka besar di kartu. */
export const compactRupiah = (n: number): string => compact.format(n);
