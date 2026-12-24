/** Panduan ukuran: baris pertama judul, kolom dipisah tab atau titik koma. Aturan sama dengan backend/internal/catalog. */
export function parseSizeGuide(text: string): { head: string[]; rows: string[][] } | null {
  const lines = text
    .split("\n")
    .filter((l) => l.trim() !== "")
    .map((l) => l.split(l.includes("\t") ? "\t" : ";").map((c) => c.trim()));
  if (lines.length < 2 || lines[0].length < 2) return null;
  return { head: lines[0], rows: lines.slice(1) };
}
