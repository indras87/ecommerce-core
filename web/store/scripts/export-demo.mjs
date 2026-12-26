// Mengekspor toko yang sedang berjalan menjadi situs statis untuk GitHub Pages (lihat demo/BACA.md).
import { cp, mkdir, readFile, readdir, rm, writeFile } from "node:fs/promises";
import { join } from "node:path";

const { STORE = "http://localhost:4390", API = "http://localhost:8099", BASE = "/ecommerce-core" } = process.env;
const root = new URL("../../../", import.meta.url).pathname;
const out = join(root, "demo");
const dist = join(root, "web/store/.demo-dist/client");
const get = async (url, token) => {
  const res = await fetch(url, token ? { headers: { Authorization: `Bearer ${token}` } } : undefined);
  if (!res.ok) throw new Error(`${res.status} ${url}`);
  return res;
};

/** Alamat toko → alamat di situs statis. */
function map(href) {
  const u = new URL(href.replace(/&amp;/g, "&"), "http://x");
  let path = u.pathname.startsWith(BASE) ? u.pathname.slice(BASE.length) || "/" : u.pathname;
  if (path === "/products") {
    const category = u.searchParams.get("category");
    const page = Number(u.searchParams.get("page") ?? 1);
    if (category) path = `/products/kategori/${category}`;
    else if (u.searchParams.get("sale")) path = "/products/promo";
    if (page > 1) path += `/page/${page}`;
    for (const k of ["category", "page", "sale"]) u.searchParams.delete(k);
  }
  if (!/\.\w+$/.test(path) && !path.endsWith("/")) path += "/";
  const query = u.searchParams.size ? `?${u.searchParams}` : "";
  return `${BASE}${path}${query}${u.hash}`.replace(/&/g, "&amp;");
}

const banner = '<div style="background:#ffc93c;color:#161a2f;text-align:center;font-weight:600;font-size:14px;padding:8px 16px">Demo: akun, pesanan, dan pembayaran hanya simulasi di browser Anda. Tidak ada uang yang berpindah.</div>';
const clean = (html) =>
  html
    .replace(/<script type="module" src="[^"]*\/page\.[^"]+\.js"><\/script>/g, "") // inisialisasi Clerk
    .replaceAll(STORE, "")
    // Tautan bayar pesanan contoh yang masih menunggu → halaman simulasi statis.
    .replace(/http:\/\/localhost:8099\/dummy\/payments\/[^"]*/g, `${BASE}/bayar/`)
    .replace(/(\s(?:href|action))="(\/(?!\/)[^"]*)"/g, (all, attr, href) => (href.startsWith(`${BASE}/_astro`) || href.startsWith(`${BASE}/bayar`) ? all : `${attr}="${map(href)}"`))
    .replace(/(\s(?:src|content))="\/(?!\/|ecommerce-core)/g, `$1="${BASE}/`)
    .replace("<head>", `<head><script src="${BASE}/demo.js"></script>`)
    .replace(/(<body[^>]*>)/, `$1${banner}`);

const save = async (path, body) => {
  const file = join(out, path);
  await mkdir(join(file, ".."), { recursive: true });
  await writeFile(file, body);
};

await rm(out, { recursive: true, force: true });
await mkdir(out, { recursive: true });
await cp(dist, out, { recursive: true });
for (const name of await readdir(join(out, "_astro"))) {
  if (!name.endsWith(".js")) continue;
  const file = join(out, "_astro", name);
  // Skrip login Clerk (memuat kunci publik akun) tidak dipakai di demo.
  if (name.startsWith("page.") || name.startsWith("internal.")) {
    await rm(file);
    continue;
  }
  const js = await readFile(file, "utf8");
  await writeFile(file, js.replace(/(["'`])\/(products|cart|checkout|orders|returns|wishlist|sign-in|sign-up)(?=["'`?#/$])/g, `$1${BASE}/$2`));
}

const scripts = join(out, "_astro/astro_scripts");
for (const name of await readdir(scripts).catch(() => [])) if (name.startsWith("before-hydration")) await writeFile(join(scripts, name), "");

const categories = (await (await get(`${API}/api/categories`)).json()).items;
const products = (await (await get(`${API}/api/products?limit=100`)).json()).items;

const variants = {};
for (const p of products) {
  const d = await (await get(`${API}/api/products/${p.id}`)).json();
  for (const v of d.variants) variants[v.id] = { stock: v.stock, price: v.price, name: d.name, sku: v.sku, size: v.size, color: v.color, image: d.images[v.color] ?? "" };
}

const cards = new Map();
const pages = ["/", "/products", "/products?sale=1", "/cart", "/syarat", "/kebijakan-privasi", "/retur-dan-refund", "/kontak", ...products.map((p) => `/products/${p.id}`)];
const lists = [["/products", products.length], ...categories.map((c) => [`/products?category=${c.slug}`, products.filter((p) => p.categorySlug === c.slug).length])];
for (const [path, total] of lists) {
  if (path !== "/products") pages.push(path);
  for (let n = 2; n <= Math.ceil(total / 12); n++) pages.push(`${path}${path.includes("?") ? "&" : "?"}page=${n}`);
}

for (const page of pages) {
  const html = clean(await (await get(`${STORE}${BASE}${page}`)).text());
  await save(join(map(page).replace(/&amp;/g, "&").split("?")[0].slice(BASE.length), "index.html"), html);
  if (page === "/products" || page === "/products?page=2") {
    for (const [card, id] of html.matchAll(/<a href="[^"]*\/products\/(\d+)\/" class="muncul[\s\S]*?<\/a>/g)) {
      const p = products.find((x) => String(x.id) === id);
      cards.set(p.id, { category: p.categorySlug, price: p.minPrice, text: `${p.name} ${p.shortDescription}`.toLowerCase(), html: card });
    }
  }
}

// Halaman akun: dirender toko demo sebagai pengguna yang sudah masuk, dari data buatan demo-seed.mjs.
const orders = {};
const account = ["/checkout", "/orders", "/returns", "/wishlist", "/sign-in", "/sign-up"];
for (const { id } of (await (await get(`${API}/api/orders?limit=50`, "demo")).json()).items) {
  const view = await (await get(`${API}/api/orders/${id}`, "demo")).json();
  if (view.payment) view.payment.redirectUrl = view.payment.redirectUrl && `${BASE}/bayar/?order=${id}`;
  orders[id] = view;
  account.push(`/orders/${id}`, `/orders/${id}/result`);
  if (view.status === "delivered") account.push(`/orders/${id}/review`);
  if (view.returnEligible) account.push(`/orders/${id}/return`);
}
const returns = (await (await get(`${API}/api/returns?limit=50`, "demo")).json()).items;
for (const r of returns) account.push(`/returns/${r.id}`);
// Pesanan yang dibuat di browser memakai nomor 101 ke atas, jadi halaman hasilnya disiapkan di sini.
for (let id = 101; id <= 130; id++) account.push(`/orders/${id}/result`);
for (const page of account) {
  let html = clean(await (await get(`${STORE}${BASE}${page}`)).text());
  const id = page.match(/^\/orders\/(\d+)$/)?.[1];
  if (id) html = html.replace(new RegExp(`${BASE}/bayar/(?!\\?)`, "g"), `${BASE}/bayar/?order=${id}`);
  await save(`${page.slice(1)}/index.html`, html);
}

// Halaman pembayaran simulasi yang asli dari API.
const methods = {};
const pay = async (path, query) => {
  let html = await (await get(`${API}/dummy/payments/DEMO${query}`)).text();
  html = html.replace(/href="(?:\/dummy\/payments\/DEMO)?\?[^"]*"/g, (link) => {
    const method = link.match(/method=([\w]+)/)?.[1];
    return `href="${BASE}/bayar/${method ? `${method}/` : ""}"`;
  });
  await save(`${path}/index.html`, html.replaceAll(STORE, BASE).replace("<head>", `<head><script src="${BASE}/demo.js"></script>`));
  return html;
};
const chooser = await pay("bayar", "?amount=1&return=http://localhost:4390/");
for (const [, id] of chooser.matchAll(/\/bayar\/(\w+)\//g)) {
  const html = await pay(`bayar/${id}`, `?amount=1&return=http://localhost:4390/&method=${id}`);
  methods[id] = html.match(/<h1>([^<]*)<\/h1>/)[1];
}

const sample = Object.values(orders)[0];
const items = [{ variantId: Number(Object.keys(variants)[0]), quantity: 1 }];
const rated = await (await fetch(`${API}/api/shipping/rates`, { method: "POST", headers: { Authorization: "Bearer demo", "Content-Type": "application/json" }, body: JSON.stringify({ address: { ...sample.address, areaId: "" }, items }) })).json();
if (!rated.rates?.length) throw new Error(`ongkir contoh gagal: ${JSON.stringify(rated)}`);
const { rates } = rated;
const wishlist = (await (await get(`${API}/api/wishlist?limit=50`, "demo")).json()).items.map((p) => p.id);

await save("demo.js", (await readFile(new URL("./demo-shim.js", import.meta.url), "utf8")).replace("__BASE__", BASE));
await save("data.json", JSON.stringify({ variants, cards: products.map((p) => cards.get(p.id) && { id: p.id, ...cards.get(p.id) }).filter(Boolean), orders, rates, methods, wishlist, returnId: returns[0].id }));
await save("404.html", `<!doctype html><meta charset="utf-8"><meta http-equiv="refresh" content="0;url=${BASE}/"><a href="${BASE}/">Ke beranda</a>`);
await save(".nojekyll", "");
await save("BACA.md", "# Demo statis\n\nDihasilkan oleh `web/store/scripts/export-demo.mjs` dari toko berisi data contoh. Jangan diedit tangan.\n");
console.log(`${pages.length + account.length + Object.keys(methods).length + 1} halaman, ${cards.size} kartu produk`);
