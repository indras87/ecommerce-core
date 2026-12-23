import type { Category, ProductSummary } from "@core/shared";

export interface OutfitPiece {
  category: Category;
  product: ProductSummary;
  image: string;
}

const HEAD_TO_TOE = ["aksesoris", "kaos", "celana", "sepatu"];
const rank = (slug: string) => (HEAD_TO_TOE.indexOf(slug) + 1 || HEAD_TO_TOE.length + 1);

/** Kategori untuk cerita "satu setelan": dari kepala sampai kaki, kategori lain di belakang, maksimal 4. */
export const outfitCategories = (categories: Category[]): Category[] => [...categories].sort((a, b) => rank(a.slug) - rank(b.slug)).slice(0, 4);

/** Pasangkan tiap kategori dengan produknya; kategori tanpa produk atau tanpa foto dilewati. */
export function outfitPieces(categories: Category[], products: (ProductSummary | undefined)[]): OutfitPiece[] {
  return categories.flatMap((category, i) => {
    const product = products[i];
    const image = product && Object.values(product.images)[0];
    return product && image ? [{ category, product, image }] : [];
  });
}

/** Harga setelan: jumlah harga termurah tiap produk. null bila ada produk yang belum punya harga. */
export function outfitPrice(pieces: OutfitPiece[]): number | null {
  const prices = pieces.map((p) => p.product.minPrice);
  return prices.length && prices.every((p) => p !== null) ? prices.reduce<number>((a, b) => a + (b ?? 0), 0) : null;
}
