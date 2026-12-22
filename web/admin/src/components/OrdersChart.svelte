<script lang="ts">
  import { BarController, BarElement, CategoryScale, Chart, Legend, LinearScale, Tooltip } from "chart.js";
  import type { ChartPoint } from "@core/shared";

  Chart.register(BarController, BarElement, CategoryScale, LinearScale, Legend, Tooltip);
  Chart.defaults.font.family = '"Instrument Sans Variable", system-ui, sans-serif';
  Chart.defaults.color = "#5d6485";

  let { points }: { points: ChartPoint[] } = $props();
  let canvas = $state<HTMLCanvasElement>();

  $effect(() => {
    if (!canvas) return;
    const chart = new Chart(canvas, {
      type: "bar",
      data: {
        labels: points.map((p) => p.month),
        datasets: [
          { label: "Total order", data: points.map((p) => p.total), backgroundColor: "#aab3e0", borderRadius: 3 },
          { label: "Berhasil", data: points.map((p) => p.successful), backgroundColor: "#1f2a6b", borderRadius: 3 },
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
