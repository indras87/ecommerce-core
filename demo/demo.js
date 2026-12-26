/* Demo statis: tidak ada server. API ditiru dari data.json, dan penyaringan daftar produk dikerjakan di browser. */
(function () {
  var BASE = "/ecommerce-core";
  var API = "https://api.demo.invalid";
  var realFetch = window.fetch.bind(window);
  var data = realFetch(BASE + "/data.json").then(function (r) { return r.json(); });
  var json = function (body, status) { return new Response(JSON.stringify(body), { status: status || 200, headers: { "Content-Type": "application/json" } }); };

  /* ---------- akun simulasi ---------- */
  var load = function (k, d) { try { return JSON.parse(localStorage.getItem(k)) || d; } catch (e) { return d; } };
  var store = function (k, v) { try { localStorage.setItem(k, JSON.stringify(v)); } catch (e) { /* mode privat */ } };
  var loggedIn = load("demo_in", false);
  var here = location.pathname.slice(BASE.length);
  if (!loggedIn && /^\/(checkout|orders|returns|wishlist|bayar)(\/|$)/.test(here)) {
    return location.replace(BASE + "/sign-in/?redirect_url=" + encodeURIComponent(location.pathname + location.search));
  }
  if (loggedIn) document.documentElement.setAttribute("data-demo-in", "");
  var css = document.createElement("style");
  css.textContent = "html[data-demo-in] [data-demo-show=signed-out]{display:none!important}html:not([data-demo-in]) [data-demo-show=signed-in]{display:none!important}";
  document.head.appendChild(css);

  var logout = function () { store("demo_in", false); location.href = BASE + "/"; };
  window.Clerk = {
    load: function () {},
    session: loggedIn ? { getToken: function () { return Promise.resolve("demo"); } } : null,
    signOut: function () { logout(); return Promise.resolve(); },
    openUserProfile: function () { alert("Demo: pengaturan akun tidak tersedia."); },
  };

  /* ---------- pesanan ---------- */
  var made = load("demo_orders", {}); // dibuat di browser ini
  var paid = load("demo_paid", {}); // pesanan contoh yang dibayar di browser ini
  var order = function (d, id) {
    var o = made[id] || d.orders[id];
    if (o && paid[id]) { o = Object.assign({}, o, { status: paid[id].status === "paid" ? "paid" : "cancelled", payment: { status: paid[id].status, expiresAt: o.payment.expiresAt, redirectUrl: null }, events: o.events.concat(paid[id].events) }); }
    return o;
  };
  var pay = function (d, id, status, method) {
    var now = new Date().toISOString();
    var events = status === "paid" ? [{ type: "payment_paid", createdAt: now, data: { reference: "DEMO-" + id, method: d.methods[method] } }] : [];
    if (made[id]) {
      made[id].status = status === "paid" ? "paid" : "cancelled";
      made[id].payment = { status: status, expiresAt: made[id].payment.expiresAt, redirectUrl: null };
      made[id].events = events;
      store("demo_orders", made);
    } else {
      paid[id] = { status: status, events: events };
      store("demo_paid", paid);
    }
  };

  var totals = function (d, items) {
    return items.reduce(function (n, i) { return n + d.variants[i.variantId].price * i.quantity; }, 0);
  };
  var voucher = function (d, code, items, shipping) {
    var subtotal = totals(d, items);
    var out = { code: code, subtotal: subtotal, itemDiscount: 0, shippingDiscount: 0, type: "fixed" };
    if (code === "HEMAT10") { out.type = "percentage"; out.itemDiscount = Math.min(Math.floor(subtotal / 10), 50000); }
    else if (code === "POTONG25K" && subtotal >= 100000) out.itemDiscount = 25000;
    else if (code === "ONGKIRGRATIS") { out.type = "free_shipping"; out.shippingDiscount = Math.min(shipping, 20000); }
    else return null;
    return out;
  };
  var fail = function (message, status) { return json({ error: { code: "demo", message: message } }, status || 400); };

  var checkout = function (d, body) {
    var ids = Object.keys(made).map(Number);
    var id = ids.length >= 30 ? 101 : Math.max.apply(null, ids.concat(100)) + 1;
    var rate = d.rates.filter(function (r) { return r.courier === body.shipping.courier && r.service === body.shipping.service; })[0];
    var off = (body.voucherCode && voucher(d, body.voucherCode, body.items, rate.price)) || { itemDiscount: 0, shippingDiscount: 0 };
    var subtotal = totals(d, body.items);
    var total = subtotal - off.itemDiscount + rate.price - off.shippingDiscount;
    var now = new Date();
    var expires = new Date(now.getTime() + 24 * 3600e3).toISOString();
    var url = BASE + "/bayar/?order=" + id;
    made[id] = {
      id: id, status: "pending_payment", createdAt: now.toISOString(), deliveredAt: null,
      items: body.items.map(function (i, n) { var v = d.variants[i.variantId]; return { id: id * 100 + n, variantId: i.variantId, name: v.name, sku: v.sku, size: v.size, color: v.color, price: v.price, quantity: i.quantity, review: null }; }),
      subtotal: subtotal, itemDiscount: off.itemDiscount, shippingCost: rate.price, shippingDiscount: off.shippingDiscount, total: total, refundedAmount: 0,
      voucherCode: body.voucherCode || null, address: body.address, shipment: null, refunds: [], returns: [], events: [], returnEligible: false, returnDeadline: null, reviewerName: "Demo",
      payment: { status: "pending", expiresAt: expires, redirectUrl: url },
    };
    store("demo_orders", made);
    return json({ orderId: id, total: total, payment: { reference: "DEMO-" + id, redirectUrl: url, expiresAt: expires } });
  };

  var wishlist = function (d) { return load("demo_wishlist", d.wishlist); };

  var api = function (d, path, method, body) {
    var m;
    if (path === "/api/cart/validate") {
      return json({ items: body.items.map(function (i) {
        var v = d.variants[i.variantId];
        if (!v) return { variantId: i.variantId, found: false, available: false };
        return Object.assign({ variantId: i.variantId, found: true, available: v.stock >= i.quantity }, v);
      }) });
    }
    if (path === "/api/shipping/rates") return json({ rates: d.rates });
    if (path === "/api/vouchers/check") {
      var found = voucher(d, body.code.toUpperCase(), body.items, body.shippingCost);
      return found ? json(found) : fail("Voucher tidak berlaku. Coba HEMAT10, POTONG25K, atau ONGKIRGRATIS.");
    }
    if (path === "/api/checkout") return checkout(d, body);
    if ((m = path.match(/^\/api\/orders\/(\d+)(\/payment)?$/))) {
      var o = order(d, m[1]);
      if (!o) return fail("Pesanan tidak ditemukan", 404);
      if (!m[2]) return json(o);
      return json({ orderId: o.id, status: o.payment ? o.payment.status : "paid", amount: o.total, expiresAt: o.payment && o.payment.expiresAt, redirectUrl: o.payment && o.payment.redirectUrl });
    }
    if (/^\/api\/orders\/\d+\/returns$/.test(path)) return json({ id: d.returnId }, 201);
    if ((m = path.match(/^\/api\/wishlist\/(\d+)$/))) {
      var list = wishlist(d).filter(function (x) { return x !== Number(m[1]); });
      if (method === "PUT") list.unshift(Number(m[1]));
      store("demo_wishlist", list);
      return json({ saved: method === "PUT" });
    }
    if (/\/reviews$/.test(path) && method === "GET") return json({ items: [], total: 0 });
    return json({}); // ulasan, retur, dan kabar stok: diterima, tidak disimpan
  };

  window.fetch = function (input, init) {
    var url = typeof input === "string" ? input : input.url || String(input);
    if (url.indexOf(API) !== 0) return realFetch(input, init);
    var path = url.slice(API.length).split("?")[0];
    return data.then(function (d) { return api(d, path, (init && init.method) || (init && init.body ? "POST" : "GET"), init && init.body ? JSON.parse(init.body) : {}); });
  };

  /* Unggah foto: tidak dikirim ke mana pun, hanya ditampilkan dari memori browser. */
  var XHR = window.XMLHttpRequest.prototype, open = XHR.open, send = XHR.send;
  XHR.open = function (method, url) { this.demo = String(url).indexOf(API) === 0; return open.apply(this, arguments); };
  XHR.send = function (form) {
    if (!this.demo) return send.apply(this, arguments);
    var xhr = this, percent = 0;
    var timer = setInterval(function () {
      percent += 20;
      if (xhr.upload.onprogress) xhr.upload.onprogress({ lengthComputable: true, loaded: percent, total: 100 });
      if (percent < 100) return;
      clearInterval(timer);
      Object.defineProperty(xhr, "status", { value: 200 });
      Object.defineProperty(xhr, "responseText", { value: JSON.stringify({ secure_url: URL.createObjectURL(form.get("file")) }) });
      if (xhr.onload) xhr.onload();
      if (xhr.onloadend) xhr.onloadend();
    }, 150);
  };

  /* ---------- tombol dan halaman akun ---------- */
  document.addEventListener("submit", function (e) {
    if (!e.target.matches("[data-demo-login]")) return;
    e.preventDefault();
    store("demo_in", true);
    var to = new URLSearchParams(location.search).get("redirect_url") || "/";
    if (to.charAt(0) !== "/" || to.charAt(1) === "/") to = "/";
    location.href = to.indexOf(BASE + "/") === 0 ? to : BASE + to;
  });
  document.addEventListener("click", function (e) {
    if (e.target.closest("[data-demo-logout]")) return logout();
    var a = e.target.closest("a[href]"); // rincian pesanan buatan browser = struknya
    var m = a && a.getAttribute("href").match(/\/orders\/(1[0-3]\d)\/?$/);
    if (m && made[m[1]]) { e.preventDefault(); location.href = BASE + "/orders/" + m[1] + "/result/"; }
  });

  var onReady = function (fn) { document.addEventListener("DOMContentLoaded", function () { data.then(fn); }); };

  if (here.indexOf("/bayar") === 0) {
    var id = new URLSearchParams(location.search).get("order");
    onReady(function (d) {
      var o = order(d, id);
      if (!o) return location.replace(BASE + "/orders/");
      document.querySelector(".total").textContent = "Rp " + o.total.toLocaleString("id-ID");
      document.querySelector(".sum dd").textContent = "DEMO-" + id;
      document.querySelectorAll('a[href^="' + BASE + '/bayar/"]').forEach(function (a) { a.href += location.search; });
      var form = document.querySelector("form");
      if (form) form.addEventListener("submit", function (e) {
        e.preventDefault();
        pay(d, id, e.submitter.value, here.split("/")[2]);
        location.href = BASE + "/orders/" + id + "/result/";
      });
    });
  }

  if (here === "/orders/") onReady(function (d) {
    var first = document.querySelector("main ul > li");
    if (!first) return;
    var badge = function (li, o) {
      if (o.status === "pending_payment") return;
      var el = li.querySelector(".badge");
      el.textContent = o.status === "paid" ? "Dibayar" : "Dibatalkan";
      el.className = "badge " + (o.status === "paid" ? "badge-ok" : "badge-bad");
    };
    Object.keys(paid).forEach(function (id) {
      var a = document.querySelector('main a[href$="/orders/' + id + '/"]');
      if (a) badge(a.closest("li"), order(d, id));
    });
    Object.keys(made).forEach(function (id) {
      var o = made[id], li = first.cloneNode(true);
      li.querySelector("h2").textContent = "#" + id;
      li.querySelectorAll("a .sr-only").forEach(function (s) { s.textContent = " pesanan #" + id; });
      var date = new Date(o.createdAt).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
      li.querySelector("p").innerHTML = '<span class="lg:block lg:text-[1.0625rem] lg:text-ink">' + date + '<span class="lg:hidden">. </span></span>' + o.items.reduce(function (n, i) { return n + i.quantity; }, 0) + " barang";
      var tag = li.querySelector(".badge");
      tag.textContent = "Menunggu pembayaran";
      tag.className = "badge badge-warn";
      badge(li, o);
      var total = li.querySelector(".price");
      if (total) total.textContent = "Rp " + o.total.toLocaleString("id-ID");
      li.querySelectorAll('a[href*="/review"]').forEach(function (a) { (a.closest("p.relative") || a).remove(); });
      li.querySelectorAll("a").forEach(function (a) { a.href = BASE + "/orders/" + id + "/result/"; });
      first.parentElement.prepend(li);
    });
  });

  // ponytail: tombol wishlist di halaman produk tetap memakai keadaan saat ekspor; halaman Wishlist mengikuti browser.
  if (here === "/wishlist/") onReady(function (d) {
    var card = document.querySelector("main a.muncul");
    if (!card) return;
    var grid = card.parentElement;
    var items = wishlist(d).map(function (id) { return d.cards.filter(function (c) { return c.id === id; })[0]; }).filter(Boolean);
    grid.innerHTML = items.length ? items.map(function (c) { return c.html; }).join("") : "<p>Wishlist masih kosong.</p>";
  });

  var params = new URLSearchParams(location.search);
  var onList = location.pathname.indexOf(BASE + "/products") === 0 && !/\/products\/\d+/.test(location.pathname);
  if (!onList) return;
  var category = params.get("category");
  if (category) return location.replace(BASE + "/products/kategori/" + encodeURIComponent(category) + "/");
  if (params.get("sale")) return location.replace(BASE + "/products/promo/");
  var search = (params.get("search") || "").trim().toLowerCase();
  var sort = params.get("sort");
  if (!search && (!sort || sort === "newest")) return;
  document.addEventListener("DOMContentLoaded", function () {
    data.then(function (d) {
      var first = document.querySelector("main a.muncul");
      if (!first) return;
      var grid = first.parentElement;
      var slug = (location.pathname.match(/kategori\/([^/]+)/) || [])[1];
      var items = d.cards.filter(function (c) { return (!slug || c.category === slug) && (!search || c.text.indexOf(search) >= 0); });
      if (sort === "price_asc") items.sort(function (a, b) { return a.price - b.price; });
      if (sort === "price_desc") items.sort(function (a, b) { return b.price - a.price; });
      if (sort === "oldest") items.reverse();
      grid.innerHTML = items.length ? items.map(function (c) { return c.html; }).join("") : "<p>Produk tidak ditemukan.</p>";
      var select = document.querySelector("select[name=sort]");
      if (select && sort) select.value = sort;
      var pages = document.querySelector('nav[aria-label*="Halaman" i]');
      if (pages) pages.remove();
    });
  });
})();
