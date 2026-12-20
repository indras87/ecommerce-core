import { describe, expect, it } from "vitest";
import { formatPriceRange, formatRupiah } from "./money";

const norm = (s: string) => s.replace(/\u00a0/g, " ");

describe("money", () => {
  it("formatRupiah memakai Rp dan pemisah ribuan", () => {
    const s = norm(formatRupiah(99000));
    expect(s).toContain("Rp");
    expect(s).toContain("99.000");
  });

  it("formatPriceRange", () => {
    expect(norm(formatPriceRange(99000, 99000))).not.toContain(" – ");
    expect(norm(formatPriceRange(99000, 119000))).toContain(" – ");
    expect(formatPriceRange(null, null)).toBe("");
    expect(formatPriceRange(1000, null)).toBe("");
  });
});
