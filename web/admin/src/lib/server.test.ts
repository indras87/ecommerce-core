import { afterEach, describe, expect, it, vi } from "vitest";
import { fakeApi } from "@core/shared/testing";
import { serverApi } from "./api";
import { bannerProducts } from "./bannerProducts";
import { guardAdmin } from "./guard";
import { formatDate, statusTone, voucherSummary } from "./labels";

afterEach(() => vi.unstubAllGlobals());
const auth = (a: object) => ({ locals: { auth: () => ({ redirectToSignIn: () => "masuk", ...a }) }, redirect: (to: string) => to }) as any;

describe("guardAdmin", () => {
  it("tamu ke halaman masuk, pelanggan ditolak, admin lolos", () => {
    expect(guardAdmin(auth({ isAuthenticated: false }))).toBe("masuk");
    for (const sessionClaims of [undefined, {}, { metadata: {} }, { metadata: { role: "Admin" } }]) expect(guardAdmin(auth({ isAuthenticated: true, sessionClaims }))).toBe("/unauthorized");
    expect(guardAdmin(auth({ isAuthenticated: true, sessionClaims: { metadata: { role: "admin" } } }))).toBeUndefined();
  });
});

describe("panggilan server", () => {
  it("token sesi terkirim; pilihan produk banner hanya id dan nama", async () => {
    const f = fakeApi({ "GET /api/admin/products": { items: [{ id: 1, name: "Kaos", minPrice: 5 }], total: 1 }, "GET /api/admin/counts": {} });
    vi.stubGlobal("fetch", f.fetch);
    const locals = { auth: () => ({ getToken: async () => "t1" }) } as unknown as App.Locals;
    expect(await bannerProducts(locals)).toEqual([{ id: 1, name: "Kaos" }]);
    await serverApi(locals, "/api/admin/counts");
    expect(f.calls.map((c) => [c.path, c.token])).toEqual([["/api/admin/products?limit=100", "Bearer t1"], ["/api/admin/counts", "Bearer t1"]]);
  });
});

describe("label", () => {
  it("ringkasan voucher menurut tipe", () => {
    const rapi = (v: Parameters<typeof voucherSummary>[0]) => voucherSummary(v).replace(/\s/g, " ");
    expect(rapi({ type: "fixed", value: 25000, maxDiscount: null })).toBe("Potongan Rp 25.000");
    expect(rapi({ type: "percentage", value: 10, maxDiscount: 50000 })).toBe("Potongan 10%, maksimal Rp 50.000");
    expect(rapi({ type: "percentage", value: 10, maxDiscount: null })).toBe("Potongan 10%");
    expect(rapi({ type: "free_shipping", value: 0, maxDiscount: null })).toBe("Gratis ongkir");
  });
  it("tanggal memakai WIB dan warna status sesuai arti", () => {
    expect(formatDate("2030-01-01T18:00:00Z")).toBe("2 Jan 2030");
    expect(["paid", "requested", "cancelled", "lainnya"].map(statusTone)).toEqual(["badge-ok", "badge-warn", "badge-bad", ""]);
  });
});
