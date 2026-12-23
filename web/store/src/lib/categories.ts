import type { Category, Page } from "@core/shared";
import { serverApi } from "./api";

/** Kategori untuk menu dan filter. Menu tetap tampil walau API gagal, jadi error menjadi daftar kosong. */
// ponytail: satu panggilan API per render; beri cache singkat bila terasa lambat.
export async function getCategories(locals: App.Locals): Promise<Category[]> {
  try {
    return (await serverApi<Page<Category>>(locals, "/api/categories")).items;
  } catch {
    return [];
  }
}

export const categoryHref = (slug: string) => `/products?${new URLSearchParams({ category: slug })}`;
