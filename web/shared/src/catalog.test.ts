// @ts-expect-error paket ini sengaja tanpa @types/node
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { BANNER_SLOTS } from "./banners";
import { colorLabel, variantLabel } from "./labels";
import { COLORS } from "./types";

describe("label varian", () => {
  it("setiap warna punya nama Indonesia; warna asing tampil apa adanya", () => {
    for (const c of COLORS) expect(colorLabel(c), c).not.toBe(c);
    expect(colorLabel("tosca")).toBe("tosca");
    expect(variantLabel({ size: "xl", color: "white" })).toBe("XL, Putih");
  });
});

describe("BANNER_SLOTS", () => {
  it("kolom wajib selalu tampil di formulir", () => {
    for (const s of BANNER_SLOTS) for (const f of s.required) expect(Object.keys(s.fields), `${s.slot}.${f}`).toContain(f);
  });

  it("daftar slot dan kolom wajib sama dengan backend", () => {
    const go = readFileSync(new URL("../../../backend/internal/banner/banner.go", import.meta.url), "utf8");
    const block = go.slice(go.indexOf("var required"), go.indexOf("}\n\n", go.indexOf("var required")));
    const backend = Object.fromEntries([...block.matchAll(/"(\w+)":\s*\{([^}]*)\}/g)].map((m) => [m[1], [...m[2].matchAll(/"(\w+)"/g)].map((x) => x[1]).sort()]));
    expect(Object.fromEntries(BANNER_SLOTS.map((s) => [s.slot, [...s.required].sort()]))).toEqual(backend);
  });
});
