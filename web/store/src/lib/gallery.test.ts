import { expect, it } from "vitest";
import { productPhotos } from "./gallery";

it("foto warna lebih dulu, lalu galeri, tanpa duplikat dan URL kosong", () => {
  const p = { name: "Kaos", images: { black: "https://a/1.jpg", white: "" }, photos: ["https://a/2.jpg", "https://a/1.jpg"] };
  expect(productPhotos(p)).toEqual([
    { url: "https://a/1.jpg", alt: "Kaos, hitam" },
    { url: "https://a/2.jpg", alt: "Kaos, foto 1" },
  ]);
  expect(productPhotos({ name: "Kaos", images: {}, photos: [] })).toEqual([]);
});
