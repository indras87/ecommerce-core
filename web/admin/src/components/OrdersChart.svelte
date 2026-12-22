<script lang="ts">
  import { BarController, BarElement, CategoryScale, Chart, Legend, LinearScale, Tooltip } from "chart.js";
  import type { ChartPoint } from "@core/shared";

  Chart.register(BarController, BarElement, CategoryScale, LinearScale, Legend, Tooltip);

  let { points }: { points: ChartPoint[] } = $props();
  let canvas = $state<HTMLCanvasElement>();

  $effect(() => {
    if (!canvas) return;
    const chart = new Chart(canvas, {
      type: "bar",
      data: {
        labels: points.map((p) => p.month),
        datasets: [
          { label: "Total order", data: points.map((p) => p.total), backgroundColor: "#94a3b8" },
          { label: "Berhasil", data: points.map((p) => p.successful), backgroundColor: "#0f172a" },
        ],
      },
      options: { responsive: true, maintainAspectRatio: false, scales: { y: { beginAtZero: true, ticks: { precision: 0 } } } },
    });
    return () => chart.destroy();
  });
</script>

<!-- Chart.js mengukur induk; astro-island berukuran 0, jadi canvas dibungkus div berukuran tetap. -->
<div class="relative h-64 w-full">
  <canvas bind:this={canvas} aria-label="Grafik order 6 bulan terakhir" role="img"></canvas>
</div>
