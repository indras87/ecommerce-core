import { describe, expect, it } from "vitest";
import { eventLabel, formatDateTime, orderStatusLabel, variantLabel } from "./labels";

describe("labels", () => {
  it("label dikenal dan cadangan ke kunci aslinya", () => {
    expect(orderStatusLabel("pending_payment")).toBe("Menunggu pembayaran");
    expect(eventLabel("tidak_dikenal")).toBe("tidak_dikenal");
  });

  it("formatDateTime memakai zona WIB", () => {
    expect(formatDateTime("2026-12-31T20:00:00Z")).toContain("1 Jan 2027");
  });

  it("variantLabel: ukuran besar, warna Indonesia, warna asing apa adanya", () => {
    expect(variantLabel({ size: "xl", color: "gray" })).toBe("XL, Abu-abu");
    expect(variantLabel({ size: "40", color: "teal" })).toBe("40, teal");
  });
});
