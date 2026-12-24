import { apiFetch, type Category, type Page, type ProductSummary } from "@core/shared";
import type { APIRoute } from "astro";
import { sitemapXml } from "../lib/seo";

export const GET: APIRoute = async ({ url }) => {
  const get = <T>(path: string) => apiFetch<T>(import.meta.env.API_URL, path);
  const paths = ["/", "/products", "/kontak", "/syarat", "/kebijakan-privasi", "/retur-dan-refund"];
  try {
    const categories = await get<Page<Category>>("/api/categories");
    paths.push(...categories.items.map((c) => `/products?category=${encodeURIComponent(c.slug)}`));
    for (let offset = 0, total = 1; offset < total; offset += 100) {
      const page = await get<Page<ProductSummary>>(`/api/products?limit=100&offset=${offset}`);
      total = page.total;
      paths.push(...page.items.map((p) => `/products/${p.id}`));
    }
  } catch {
    // Sitemap yang isinya kurang lebih buruk daripada tidak ada: mesin pencari mencoba lagi nanti.
    return new Response("Sitemap belum bisa dibuat", { status: 503 });
  }
  return new Response(sitemapXml(import.meta.env.PUBLIC_SITE_URL || url.origin, paths), { headers: { "Content-Type": "application/xml; charset=utf-8" } });
};
