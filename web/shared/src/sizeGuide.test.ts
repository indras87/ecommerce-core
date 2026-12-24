import { expect, it } from "vitest";
import { parseSizeGuide } from "./sizeGuide";

it("parseSizeGuide: tab atau titik koma; kosong atau tanpa isi = null", () => {
  expect(parseSizeGuide("Ukuran\tDada\nM\t100")).toEqual({ head: ["Ukuran", "Dada"], rows: [["M", "100"]] });
  expect(parseSizeGuide("Ukuran;Panjang\r\n\nL; 70,5")?.rows).toEqual([["L", "70,5"]]);
  for (const bad of ["", "Ukuran;Dada", "satu\ndua"]) expect(parseSizeGuide(bad)).toBeNull();
});
