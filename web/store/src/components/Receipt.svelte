<script lang="ts">
  import { formatRupiah, type OrderView } from "@core/shared";
  import { formatDateTime, variantLabel } from "../lib/labels";
  import { itemCount, paidInfo } from "../lib/receipt";

  let { order }: { order: OrderView } = $props();
  const paid = $derived(paidInfo(order));
  const rows = $derived(
    [
      ["Pesanan", `#${order.id}`],
      ["Tanggal", `${formatDateTime(paid.paidAt)} WIB`],
      ["Pembayaran", paid.method],
      ["Referensi", paid.reference],
    ].filter(([, value]) => value),
  );
  const voucher = $derived(order.voucherCode ? ` (${order.voucherCode})` : "");
</script>

{#snippet amount(label: string, value: string)}
  <div class="flex justify-between gap-4"><dt>{label}</dt><dd class="shrink-0">{value}</dd></div>
{/snippet}

<div class="struk-celah">
  <article class="struk" aria-label="Struk pesanan #{order.id}">
    <header class="text-center">
      <p class="font-display text-4xl font-extrabold tracking-[-0.03em] text-nila-900">Toko<span class="text-kunyit-400">.</span></p>
      <p>Struk pembayaran</p>
    </header>

    <dl class="struk-bagian">
      {#each rows as [label, value] (label)}
        <div class="flex justify-between gap-4"><dt class="text-mist">{label}</dt><dd class="text-right wrap-anywhere">{value}</dd></div>
      {/each}
    </dl>

    <ul class="struk-bagian space-y-2.5">
      {#each order.items as i (i.id)}
        <li>
          <p class="font-bold text-nila-900">{i.name} <span class="font-normal text-mist">{variantLabel(i)}</span></p>
          <p class="flex justify-between gap-4"><span>{i.quantity} × {formatRupiah(i.price)}</span><span class="shrink-0">{formatRupiah(i.price * i.quantity)}</span></p>
        </li>
      {/each}
    </ul>

    <dl class="struk-bagian">
      {@render amount(`Subtotal, ${itemCount(order)} barang`, formatRupiah(order.subtotal))}
      {#if order.itemDiscount > 0}{@render amount(`Diskon barang${voucher}`, `-${formatRupiah(order.itemDiscount)}`)}{/if}
      {@render amount("Ongkir", formatRupiah(order.shippingCost))}
      {#if order.shippingDiscount > 0}{@render amount(`Diskon ongkir${voucher}`, `-${formatRupiah(order.shippingDiscount)}`)}{/if}
      <div class="mt-2 flex items-baseline justify-between gap-4 text-xl font-bold text-nila-900"><dt>TOTAL</dt><dd>{formatRupiah(order.total)}</dd></div>
      {#if order.refundedAmount > 0}{@render amount("Sudah direfund", formatRupiah(order.refundedAmount))}{/if}
    </dl>

    <div class="struk-bagian relative">
      <p class="text-mist">Dikirim ke</p>
      <p class="pr-28">{order.address.recipientName}<br />{order.address.city}, {order.address.province}</p>
      <p class="struk-cap">Lunas</p>
    </div>

    <p class="struk-bagian text-center">Terima kasih sudah belanja.</p>
  </article>
</div>
