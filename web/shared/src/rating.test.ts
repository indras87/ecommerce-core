import { expect, it } from "vitest";
import { formatRating, ratingText } from "./rating";

it("formatRating selalu satu angka di belakang koma", () => {
  expect([formatRating(4), formatRating(4.6), formatRating(3.25), formatRating(0)]).toEqual(["4,0", "4,6", "3,3", "0,0"]);
});

it("ratingText kosong tanpa ulasan", () => {
  expect([ratingText({ average: 4.6, count: 28 }), ratingText({ average: 0, count: 0 }), ratingText()]).toEqual(["4,6 (28)", "", ""]);
});
