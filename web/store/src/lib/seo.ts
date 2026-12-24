import type { ProductDetail } from "@core/shared";

export const clip = (text: string, max = 160): string => {
  const t = text.replace(/\s+/g, " ").trim();
  if (t.length <= max) return t;
  const cut = t.slice(0, max);
  const space = cut.slice(0, max - 1).lastIndexOf(" ");
  return `${cut.slice(0, space > 0 ? space : max - 1)}…`;
};

const base = (site: string) => site.replace(/\/+$/, "");

/** Hanya category dan page yang membedakan isi; parameter lain dibuang. Tanpa alamat toko: "". */
export const canonical = (site: string, url: URL): string => {
  if (!site) return "";
  const q = new URLSearchParams();
  for (const key of ["category", "page"]) {
    const v = url.searchParams.get(key);
    if (v && !(key === "page" && v === "1")) q.set(key, v);
  }
  return `${base(site)}${url.pathname}${q.size ? `?${q}` : ""}`;
};

/** Halaman akun, keranjang, dan hasil pencarian tidak masuk mesin pencari. */
export const isPrivatePage = (url: URL): boolean => /^\/(cart|checkout|orders|returns|wishlist|sign-in|sign-up)(\/|$)/.test(url.pathname) || url.searchParams.has("search");

export const productJsonLd = (p: ProductDetail, site: string): string =>
  JSON.stringify({
    "@context": "https://schema.org",
    "@type": "Product",
    name: p.name,
    description: clip(`${p.shortDescription}. ${p.description}`, 500),
    image: [...Object.values(p.images), ...p.photos],
    offers: {
      "@type": "AggregateOffer",
      priceCurrency: "IDR",
      lowPrice: p.minPrice,
      highPrice: p.maxPrice,
      availability: `https://schema.org/${p.variants.some((v) => v.stock > 0) ? "InStock" : "OutOfStock"}`,
      url: site ? `${base(site)}/products/${p.id}` : undefined,
    },
    aggregateRating: p.reviews?.count ? { "@type": "AggregateRating", ratingValue: p.reviews.average, reviewCount: p.reviews.count } : undefined,
    // "<" di-escape supaya teks produk tidak bisa menutup tag <script>.
  }).replace(/</g, "\\u003c");

const xml = (s: string) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

export const sitemapXml = (site: string, paths: string[]): string =>
  `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${paths.map((p) => `<url><loc>${xml(base(site) + p)}</loc></url>`).join("\n")}\n</urlset>\n`;

/** Hanya alamat https publik yang boleh diindeks; server uji coba biarkan PUBLIC_SITE_URL kosong. */
export const robotsTxt = (site: string): string => {
  const s = base(site);
  if (!/^https:\/\/(?!localhost|127\.)/.test(s)) return "User-agent: *\nDisallow: /\n";
  return `User-agent: *\nAllow: /\nSitemap: ${s}/sitemap.xml\n`;
};
