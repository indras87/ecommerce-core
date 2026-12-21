import { describe, expect, it } from "vitest";
import { validateReturn, type ReturnInput } from "./returnForm";

const ok: ReturnInput = {
  items: [{ orderItemId: 1, quantity: 1, max: 2 }],
  reason: "damaged",
  description: "Kancing baju lepas saat dibuka",
  photoUrls: [],
};

describe("validateReturn", () => {
  it("input valid tanpa error", () => {
    expect(validateReturn(ok)).toEqual({});
    expect(validateReturn({ ...ok, photoUrls: ["a", "b", "c"] })).toEqual({});
  });

  it("minimal satu item dan jumlah 1..max", () => {
    expect(validateReturn({ ...ok, items: [] }).items).toBeTruthy();
    for (const quantity of [0, 3, 1.5]) expect(validateReturn({ ...ok, items: [{ orderItemId: 1, quantity, max: 2 }] }).items).toBeTruthy();
  });

  it("alasan harus salah satu yang dikenal", () => {
    expect(validateReturn({ ...ok, reason: "" }).reason).toBeTruthy();
    expect(validateReturn({ ...ok, reason: "bosan" }).reason).toBeTruthy();
    for (const reason of ["damaged", "wrong_item", "not_as_described", "size_issue", "other"]) expect(validateReturn({ ...ok, reason })).toEqual({});
  });

  it("deskripsi 10-1000 karakter setelah trim", () => {
    expect(validateReturn({ ...ok, description: "  pendek   " }).description).toBeTruthy();
    expect(validateReturn({ ...ok, description: "x".repeat(10) })).toEqual({});
    expect(validateReturn({ ...ok, description: "x".repeat(1000) })).toEqual({});
    expect(validateReturn({ ...ok, description: "x".repeat(1001) }).description).toBeTruthy();
  });

  it("maksimal 3 foto", () => {
    expect(validateReturn({ ...ok, photoUrls: ["a", "b", "c", "d"] }).photoUrls).toBeTruthy();
  });
});
