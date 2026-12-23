import type { AdminProductSummary, Page } from "@core/shared";
import { serverApi } from "./api";

/** Pilihan produk untuk form banner. */
// ponytail: 100 produk terbaru (batas API); ganti dengan pencarian bila katalog lebih besar.
export async function bannerProducts(locals: App.Locals): Promise<{ id: number; name: string }[]> {
  const page = await serverApi<Page<AdminProductSummary>>(locals, "/api/admin/products?limit=100");
  return page.items.map(({ id, name }) => ({ id, name }));
}
