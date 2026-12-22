import { describe, expect, it } from "vitest";
import { paymentOutcome } from "./paymentOutcome";

describe("paymentOutcome", () => {
  it("menganggap pembayaran yang sudah direfund tetap berhasil", () => {
    for (const s of ["paid", "partially_refunded", "refunded"]) expect(paymentOutcome(s)).toBe("success");
  });
  it("memisahkan pending, kedaluwarsa, dan gagal", () => {
    expect(paymentOutcome("pending")).toBe("pending");
    expect(paymentOutcome("expired")).toBe("expired");
    expect(paymentOutcome("failed")).toBe("failed");
  });
});
