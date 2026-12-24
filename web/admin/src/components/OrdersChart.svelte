<script lang="ts">
  import { BarController, BarElement, CategoryScale, Chart, LinearScale, Tooltip } from "chart.js";
  import type { ChartPoint } from "@core/shared";

  Chart.register(BarController, BarElement, CategoryScale, LinearScale, Tooltip);
  Chart.defaults.font.family = '"Figtree Variable", system-ui, sans-serif';
  Chart.defaults.font.size = 13;
  Chart.defaults.color = "#ffffff";

  let { points }: { points: ChartPoint[] } = $props();
  let canvas = $state<HTMLCanvasElement>();

  const css = (name: string) => getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  const month = (m: string) => new Date(`${m}-01T00:00:00Z`).toLocaleDateString("id-ID", { month: "short", timeZone: "UTC" });

  $effect(() => {
    if (!canvas) return;
    const chart = new Chart(canvas, {
      type: "bar",
      data: {
        labels: points.map((p) => month(p.month)),
        datasets: [
          { label: "Berhasil", data: points.map((p) => p.successful), backgroundColor: css("--color-kunyit-400"), maxBarThickness: 24 },
          { label: "Belum selesai atau batal", data: points.map((p) => p.total - p.successful), backgroundColor: css("--color-seri-3"), maxBarThickness: 24, borderRadius: { topLeft: 4, topRight: 4 } },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        animation: matchMedia("(prefers-reduced-motion: reduce)").matches ? false : undefined,
        interaction: { mode: "index", intersect: false },
        scales: {
          x: { stacked: true, grid: { display: false }, border: { display: false } },
          y: { stacked: true, beginAtZero: true, ticks: { precision: 0, maxTicksLimit: 5 }, grid: { color: "rgb(255 255 255 / 0.2)" }, border: { display: false } },
        },
      },
    });
    return () => chart.destroy();
  });
</script>

<ul class="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-sm">
  <li class="flex items-center gap-2"><span class="size-2.5 rounded-[3px] bg-kunyit-400"></span>Berhasil</li>
  <li class="flex items-center gap-2"><span class="size-2.5 rounded-[3px] bg-seri-3"></span>Belum selesai atau batal</li>
</ul>
<!-- Chart.js mengukur induk; astro-island berukuran 0, jadi canvas dibungkus div berukuran tetap. -->
<div class="relative mt-4 h-72 w-full">
  <canvas bind:this={canvas} aria-hidden="true"></canvas>
</div>
<table class="sr-only">
  <caption>Order per bulan</caption>
  <thead><tr><th>Bulan</th><th>Berhasil</th><th>Total</th></tr></thead>
  <tbody>{#each points as p (p.month)}<tr><td>{month(p.month)}</td><td>{p.successful}</td><td>{p.total}</td></tr>{/each}</tbody>
</table>
