<script lang="ts">
  import { ApiError, type PaymentStatus } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { paymentOutcome } from "../lib/paymentOutcome";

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
  <p class="text-mist">{error || "Memeriksa pembayaran…"}</p>
{:else if paymentOutcome(payment.status) === "success"}
  <div role="status" class="panel max-w-md p-6">
    <p class="font-display text-2xl font-bold text-ok">Pembayaran berhasil</p>
    <p class="mt-1 text-sm text-mist">Pesanan Anda sedang kami siapkan.</p>
    <a href="/orders/{orderId}" class="btn-primary mt-5">Lihat pesanan</a>
  </div>
{:else if paymentOutcome(payment.status) === "pending"}
  <div role="status" class="panel max-w-md p-6">
    {#if done}
      <p class="font-display text-2xl font-bold">Menunggu pembayaran</p>
      <p class="mt-1 text-sm text-mist">Bayar sebelum {expiry(payment.expiresAt)}.</p>
      {#if payment.redirectUrl}
        <a href={payment.redirectUrl} class="btn-accent mt-5">Bayar sekarang</a>
      {/if}
    {:else}
      <p class="text-mist">Memeriksa pembayaran…</p>
    {/if}
  </div>
{:else}
  <div role="status" class="panel max-w-md p-6">
    <p class="font-display text-2xl font-bold text-bad">
      {paymentOutcome(payment.status) === "expired" ? "Pembayaran kedaluwarsa" : "Pembayaran gagal"}
    </p>
    <p class="mt-1 text-sm text-mist">Pesanan dibatalkan dan stok dikembalikan. Anda bisa memesan lagi dari keranjang.</p>
    <a href="/cart" class="btn-primary mt-5">Ke keranjang</a>
  </div>
{/if}
