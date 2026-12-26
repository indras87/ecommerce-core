// Mengisi database demo dengan pesanan, ulasan, retur, dan wishlist lewat API asli (lihat export-demo.mjs).
const { API = "http://localhost:8099" } = process.env;

async function call(method, path, body, token = "demo") {
  const res = await fetch(API + path, { method, headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/json" }, body: body && JSON.stringify(body) });
  const text = await res.text();
  if (!res.ok) throw new Error(`${method} ${path}: ${res.status} ${text}`);
  return text ? JSON.parse(text) : {};
}

export const address = { recipientName: "Rani Pratiwi", phone: "081234567890", address: "Jalan Melati No. 8", district: "Coblong", city: "Bandung", province: "Jawa Barat", postalCode: "40132", areaId: "" };

const products = (await call("GET", "/api/products?limit=100")).items;
const variants = [];
for (const p of products.slice(0, 8)) variants.push((await call("GET", `/api/products/${p.id}`)).variants.find((v) => v.stock > 3));

async function order(picks, { voucherCode, method, status } = {}) {
  const items = picks.map(([i, quantity]) => ({ variantId: variants[i].id, quantity }));
  const [rate] = (await call("POST", "/api/shipping/rates", { address, items })).rates;
  const sum = picks.reduce((n, [i, q]) => n + variants[i].price * q, 0);
  const off = voucherCode ? await call("POST", "/api/vouchers/check", { code: voucherCode, items, shippingCost: rate.price }) : { itemDiscount: 0, shippingDiscount: 0 };
  const res = await call("POST", "/api/checkout", { items, address, shipping: { courier: rate.courier, service: rate.service }, voucherCode, expectedTotal: sum - off.itemDiscount + rate.price - off.shippingDiscount });
  if (status !== "pending") {
    const pay = await fetch(`${API}/dummy/payments/${res.payment.reference}/notify`, { method: "POST", redirect: "manual", body: new URLSearchParams({ amount: res.total, status: "paid", method, return: "http://localhost:4390/" }) });
    if (pay.status >= 400) throw new Error(`bayar ${res.orderId}: ${pay.status} ${await pay.text()}`);
  }
  if (status === "shipped" || status === "delivered") {
    await call("POST", `/api/admin/orders/${res.orderId}/shipment`, undefined, "admin");
    for (let n = 0; n < 6; n++) {
      const view = await call("GET", `/api/orders/${res.orderId}`);
      if (view.status === status) break;
      await call("POST", `/api/admin/orders/${res.orderId}/shipment/simulate-next`, undefined, "admin");
    }
  }
  return call("GET", `/api/orders/${res.orderId}`);
}

const done = await order([[0, 1], [1, 2]], { method: "bca_va", status: "delivered", voucherCode: "HEMAT10" });
await call("PUT", `/api/orders/${done.id}/reviews`, { items: [{ orderItemId: done.items[0].id, rating: 5, body: "Bahannya adem dan jahitannya rapi.", photoUrls: [] }] });
const back = await order([[2, 1]], { method: "gopay", status: "delivered" });
await call("POST", `/api/orders/${back.id}/returns`, { items: [{ orderItemId: back.items[0].id, quantity: 1 }], reason: "size_issue", description: "Ukurannya terlalu kecil, mohon ditukar.", photoUrls: [] });
await order([[3, 1]], { method: "qris", status: "shipped" });
await order([[4, 1]], { method: "dana", status: "paid" });
await order([[5, 1]], { status: "pending" });
for (const p of products.slice(6, 9)) await call("PUT", `/api/wishlist/${p.id}`);
console.log("data demo siap");
