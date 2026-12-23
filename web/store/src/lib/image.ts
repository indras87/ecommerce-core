/**
 * URL gambar dengan lebar yang dibutuhkan saja. Foto unggahan admin bisa 5 MB; Cloudinary dan Unsplash
 * mengecilkannya lewat URL. Host lain dikembalikan apa adanya.
 */
export function sizedImage(url: string, width: number): string {
  if (url.startsWith("https://res.cloudinary.com/")) return url.replace("/image/upload/", `/image/upload/f_auto,q_auto,c_limit,w_${width}/`);
  if (url.startsWith("https://images.unsplash.com/")) {
    const u = new URL(url);
    const [w, h] = ["w", "h"].map((k) => Number(u.searchParams.get(k)));
    if (w > 0 && h > 0) u.searchParams.set("h", String(Math.round((h * width) / w)));
    u.searchParams.set("w", String(width));
    return u.href;
  }
  return url;
}
