/** Bintang di kotak 24×24, dipakai store dan admin. */
export const STAR_PATH = "M12 3.4l2.6 5.4 5.9.8-4.3 4.1 1 5.9L12 16.8l-5.2 2.8 1-5.9-4.3-4.1 5.9-.8z";

export const MAX_REVIEW_BODY = 1000;

/** "4,6" untuk rata-rata bintang. */
export const formatRating = (n: number): string => n.toLocaleString("id-ID", { minimumFractionDigits: 1, maximumFractionDigits: 1 });

/** "4,6 (28)" untuk kartu produk; kosong bila belum ada ulasan. */
export const ratingText = (r?: { average: number; count: number }): string => (r?.count ? `${formatRating(r.average)} (${r.count})` : "");
