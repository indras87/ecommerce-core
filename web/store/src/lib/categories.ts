import type { Category, Page } from "@core/shared";
import { serverApi } from "./api";

/** Kategori untuk menu dan filter, diambil sekali per permintaan halaman. Bila API gagal, menu tetap tampil tanpa kategori. */
export function getCategories(locals: App.Locals): Promise<Category[]> {
  return (locals.categories ??= serverApi<Page<Category>>(locals, "/api/categories").then((p) => p.items, () => []));
}

export const categoryHref = (slug: string) => `/products?${new URLSearchParams({ category: slug })}`;
