<script lang="ts">
  import { ApiError, type PaymentStatus } from "@core/shared";
  import { clientApi } from "../lib/api";

  let { orderId }: { orderId: number } = $props();

  const INTERVAL_MS = 2000;
  const MAX_POLLS = 15;

  let payment = $state<PaymentStatus | null>(null);
  let notFound = $state(false);
  let error = $state("");
  let done = $state(false);

  $effect(() => {
    let polls = 0;
    let stopped = false;
    let timer: ReturnType<typeof setTimeout> | undefined;

    async function poll() {
      polls++;
      try {
        payment = await clientApi<PaymentStatus>(`/api/orders/${orderId}/payment`);
        error = "";
        if (payment.status !== "pending") return finish();
      } catch (e) {
        if (e instanceof ApiError && e.status === 404) {
          notFound = true;
          return finish();
        }
        error = e instanceof ApiError ? e.message : "Gagal memeriksa pembayaran.";
      }
      if (polls >= MAX_POLLS) return finish();
      if (!stopped) timer = setTimeout(poll, INTERVAL_MS);
    }
    const finish = () => (done = true);

    poll();
    return () => {
      stopped = true;
      clearTimeout(timer);
    };
  });

  const expiry = (s: string) => new Date(s).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
</script>

{#if notFound}
  <p>Pesanan tidak ditemukan</p>
{:else if !payment}
  <p class="text-slate-500">{error || "Memeriksa pembayaran…"}</p>
{:else if payment.status === "paid"}
  <div role="status">
    <p class="text-lg font-medium text-green-700">Pembayaran berhasil</p>
    <a href="/orders/{orderId}" class="mt-3 inline-block rounded bg-slate-900 px-4 py-2 text-sm text-white">Lihat pesanan</a>
  </div>
{:else if payment.status === "pending"}
  <div role="status">
    {#if done}
      <p class="text-lg font-medium">Menunggu pembayaran</p>
      <p class="mt-1 text-sm text-slate-500">Bayar sebelum {expiry(payment.expiresAt)}.</p>
      {#if payment.redirectUrl}
        <a href={payment.redirectUrl} class="mt-3 inline-block rounded bg-slate-900 px-4 py-2 text-sm text-white">Bayar sekarang</a>
      {/if}
    {:else}
      <p class="text-slate-500">Memeriksa pembayaran…</p>
    {/if}
  </div>
{:else}
  <div role="status">
    <p class="text-lg font-medium text-red-700">
      {payment.status === "expired" ? "Pembayaran kedaluwarsa" : "Pembayaran gagal"}, pesanan dibatalkan.
    </p>
    <a href="/cart" class="mt-3 inline-block rounded bg-slate-900 px-4 py-2 text-sm text-white">Ke keranjang</a>
  </div>
{/if}
