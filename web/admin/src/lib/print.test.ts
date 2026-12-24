import { expect, it } from "vitest";
import { parseIds } from "./print";

it("parseIds membuang yang tidak valid dan membatasi 20", () => {
  expect(parseIds("3,3,x,-1,4,1.5,0")).toEqual([3, 4]);
  expect(parseIds(Array.from({ length: 25 }, (_, i) => i + 1).join(","))).toHaveLength(20);
  expect(parseIds(null)).toEqual([]);
});
