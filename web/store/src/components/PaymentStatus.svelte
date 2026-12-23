<script lang="ts">
  import { ApiError, type OrderView, type PaymentStatus } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { paymentOutcome } from "../lib/paymentOutcome";
  import Receipt from "./Receipt.svelte";

  let { orderId }: { orderId: number } = $props();

  const INTERVAL_MS = 2000;
  const MAX_POLLS = 15;

  let payment = $state<PaymentStatus | null>(null);
  let notFound = $state(false);
  let error = $state("");
  let done = $state(false);
  let order = $state<OrderView | null>(null);
  let receiptError = $state("");

  async function loadReceipt() {
    try {
      order = await clientApi<OrderView>(`/api/orders/${orderId}`);
    } catch {
      receiptError = "Struk belum bisa dimuat. Rinciannya tetap ada di halaman pesanan.";
    }
  }

  $effect(() => {
    let polls = 0;
    let stopped = false;
    let timer: ReturnType<typeof setTimeout> | undefined;

    async function poll() {
      polls++;
      try {
        payment = await clientApi<PaymentStatus>(`/api/orders/${orderId}/payment`);
        error = "";
        if (paymentOutcome(payment.status) === "success") void loadReceipt();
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
  <div class="panel-soft flex min-h-75 flex-col items-start justify-center gap-4 md:px-14">
    <p class="font-display text-[1.75rem] leading-tight font-extrabold text-nila-900 md:text-[2.5rem]">Pesanan tidak ditemukan</p>
    <a href="/orders" class="btn-primary mt-1">Pesanan saya</a>
  </div>
{:else if !payment || (paymentOutcome(payment.status) === "pending" && !done)}
  <div class="panel-soft flex min-h-75 items-center md:px-14" role="status"><p class="text-lg">{error || "Memeriksa pembayaran…"}</p></div>
{:else if paymentOutcome(payment.status) === "success"}
  <div class="on-dark grid bg-nila-700 text-white lg:grid-cols-2">
    <div class="flex flex-col items-start justify-center gap-5 p-6 md:gap-7 md:p-14 lg:sticky lg:top-(--kop) lg:max-h-[calc(100svh-var(--kop)-var(--dok))] lg:min-h-160">
      <div role="status">
        <h2 class="text-[2.875rem] leading-none font-extrabold md:text-[5rem] lg:text-[clamp(3rem,5.2vw,5rem)]">Pembayaran berhasil</h2>
        <p class="mt-5 max-w-130 text-[1.0625rem] md:mt-7 md:text-xl">Pesanan #{orderId} sedang kami siapkan. Nomor resi muncul di halaman pesanan setelah paket dikirim.</p>
      </div>
      <div class="flex flex-wrap gap-2.5">
        <a href="/orders/{orderId}" class="btn-accent">Lihat pesanan</a>
        <button type="button" class="btn-light" disabled={!order} onclick={() => print()}>Cetak struk</button>
        <a href="/products" class="btn-light">Belanja lagi</a>
      </div>
    </div>
    <div class="flex min-h-160 justify-center bg-nila-600 px-4 py-10 md:px-9 md:py-14">
      {#if order}
        <Receipt {order} />
      {:else}
        <p class="self-center text-center text-lg" role="status">{receiptError || "Mencetak struk…"}</p>
      {/if}
    </div>
  </div>
{:else if paymentOutcome(payment.status) === "pending"}
  <div role="status" class="flex min-h-75 flex-col items-start justify-center gap-4 bg-kunyit-400 p-6 text-ink md:min-h-90 md:px-14">
    <h2 class="text-[1.75rem] font-extrabold md:text-[2.5rem]">Menunggu pembayaran</h2>
    <p>Bayar sebelum {expiry(payment.expiresAt)}.</p>
    <a href={payment.redirectUrl ?? `/orders/${orderId}`} class="btn-primary mt-1 [--sapuan:#fff]">{payment.redirectUrl ? "Bayar sekarang" : "Lihat pesanan"}</a>
  </div>
{:else}
  <div role="status" class="flex min-h-75 flex-col items-start justify-center gap-4 border border-line p-6 md:min-h-90 md:px-14">
    <span class="badge badge-bad">{paymentOutcome(payment.status) === "expired" ? "Kedaluwarsa" : "Gagal"}</span>
    <h2 class="text-[1.75rem] font-extrabold md:text-[2.5rem]">{paymentOutcome(payment.status) === "expired" ? "Pembayaran kedaluwarsa" : "Pembayaran gagal"}</h2>
    <p>Pesanan dibatalkan dan stok dikembalikan. Anda bisa memesan lagi dari halaman produk.</p>
    <a href="/products" class="btn-primary mt-1">Lihat produk</a>
  </div>
{/if}
