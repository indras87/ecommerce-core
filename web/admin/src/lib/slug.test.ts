import { describe, expect, it } from "vitest";
import { slugify } from "./slug";

describe("slugify", () => {
  it("huruf kecil, simbol jadi tanda hubung, tanda hubung ganda dirapikan", () => {
    expect(slugify("Kaos Polos!")).toBe("kaos-polos");
    expect(slugify("  Celana -- Chino  ")).toBe("celana-chino");
    expect(slugify("Tas & Dompet 2")).toBe("tas-dompet-2");
  });

  it("aksen dibuang dan nama tanpa karakter valid jadi kosong", () => {
    expect(slugify("Café Ünik")).toBe("cafe-unik");
    expect(slugify("!!!")).toBe("");
  });

  it("dibatasi 100 karakter tanpa tanda hubung di ujung", () => {
    const s = slugify(`${"a".repeat(99)} b`);
    expect(s).toBe("a".repeat(99));
    expect(slugify("a ".repeat(100)).length).toBeLessThanOrEqual(100);
  });
});
