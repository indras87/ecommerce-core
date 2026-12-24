import { expect, it } from "vitest";
import { sizedImage } from "./image";

it("Cloudinary: menyisipkan ukuran", () => {
  expect(sizedImage("https://res.cloudinary.com/demo/image/upload/v1/a.jpg", 720)).toBe("https://res.cloudinary.com/demo/image/upload/f_auto,q_auto,c_limit,w_720/v1/a.jpg");
});

it("Unsplash: lebar berubah, rasio dan potongan tetap", () => {
  const u = new URL(sizedImage("https://images.unsplash.com/photo-1?crop=focalpoint&fp-y=0.62&fit=crop&w=900&h=1125&q=80", 720));
  expect(Object.fromEntries(u.searchParams)).toEqual({ crop: "focalpoint", "fp-y": "0.62", fit: "crop", w: "720", h: "900", q: "80" });
  expect(sizedImage("https://images.unsplash.com/photo-1", 400)).toBe("https://images.unsplash.com/photo-1?w=400");
});

it("host lain dan teks kosong tidak berubah", () => {
  expect(sizedImage("https://placehold.co/600x600?text=x", 400)).toBe("https://placehold.co/600x600?text=x");
  expect(sizedImage("", 400)).toBe("");
});
