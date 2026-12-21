import { describe, expect, it } from "vitest";
import { isoToLocal, localToIso, validateVoucher, type VoucherInput } from "./voucherForm";

const ok: VoucherInput = {
  code: "HEMAT10",
  type: "percentage",
  value: 10,
  maxDiscount: 50000,
  minSubtotal: 0,
  startsAt: "2026-01-01T00:00:00Z",
  endsAt: "2026-02-01T00:00:00Z",
  usageLimit: null,
  perUserLimit: 1,
};

describe("validateVoucher", () => {
  it("input valid tanpa error; kode tidak diperiksa saat ubah", () => {
    expect(validateVoucher(ok)).toEqual({});
    expect(validateVoucher({ ...ok, code: undefined })).toEqual({});
  });

  it("kode 3-32 karakter [A-Za-z0-9_-]", () => {
    for (const code of ["ab", "a".repeat(33), "HEMAT 10", "HEMAT!"]) expect(validateVoucher({ ...ok, code }).code).toBeTruthy();
    expect(validateVoucher({ ...ok, code: "a_b-3" })).toEqual({});
  });

  it("nilai menurut tipe", () => {
    expect(validateVoucher({ ...ok, value: 0 }).value).toBeTruthy();
    expect(validateVoucher({ ...ok, value: 101 }).value).toBeTruthy();
    expect(validateVoucher({ ...ok, type: "fixed", value: 100_000_000, maxDiscount: null })).toEqual({});
    expect(validateVoucher({ ...ok, type: "fixed", value: 100_000_001, maxDiscount: null }).value).toBeTruthy();
    expect(validateVoucher({ ...ok, type: "free_shipping", value: 0 })).toEqual({});
    expect(validateVoucher({ ...ok, type: "free_shipping", value: 5 }).value).toBeTruthy();
  });

  it("maxDiscount tidak berlaku untuk nominal dan dibatasi", () => {
    expect(validateVoucher({ ...ok, type: "fixed", value: 5000, maxDiscount: 1000 }).maxDiscount).toBeTruthy();
    expect(validateVoucher({ ...ok, maxDiscount: 0 }).maxDiscount).toBeTruthy();
    expect(validateVoucher({ ...ok, maxDiscount: null })).toEqual({});
  });

  it("periode: mulai harus sebelum berakhir dan wajib diisi", () => {
    expect(validateVoucher({ ...ok, endsAt: ok.startsAt }).endsAt).toBeTruthy();
    expect(validateVoucher({ ...ok, startsAt: "" }).endsAt).toBeTruthy();
  });

  it("minimum belanja dan batas pemakaian", () => {
    expect(validateVoucher({ ...ok, minSubtotal: -1 }).minSubtotal).toBeTruthy();
    expect(validateVoucher({ ...ok, usageLimit: 0 }).usageLimit).toBeTruthy();
    expect(validateVoucher({ ...ok, perUserLimit: 1.5 }).perUserLimit).toBeTruthy();
    expect(validateVoucher({ ...ok, usageLimit: 100 })).toEqual({});
  });
});

describe("konversi tanggal", () => {
  it("localToIso dan isoToLocal saling balik", () => {
    const iso = localToIso("2026-03-04T10:30");
    expect(iso).toMatch(/Z$/);
    expect(isoToLocal(iso)).toBe("2026-03-04T10:30");
    expect(localToIso("")).toBe("");
    expect(isoToLocal("bukan tanggal")).toBe("");
  });
});
