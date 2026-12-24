import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fail, fakeApi } from "@core/shared/testing";
import { clientApi, clientToken, serverApi } from "./api";
import { requireUser } from "./auth";
import { getBanners } from "./banners";
import { categoryHref, getCategories } from "./categories";

const locals = (token: string | null = "t1") => ({ auth: () => ({ isAuthenticated: !!token, getToken: async () => token }) }) as unknown as App.Locals;
const net = (routes: Parameters<typeof fakeApi>[0]) => {
  const f = fakeApi(routes);
  vi.stubGlobal("fetch", f.fetch);
  return f;
};
beforeEach(() => vi.stubGlobal("window", {}));
afterEach(() => vi.unstubAllGlobals());

describe("panggilan API", () => {
  it("server: token sesi Clerk ikut terkirim; tamu tanpa header Authorization", async () => {
    const f = net({ "GET /api/orders": { items: [], total: 0 } });
    await serverApi(locals(), "/api/orders");
    await serverApi(locals(null), "/api/orders");
    expect(f.calls.map((c) => c.token)).toEqual(["Bearer t1", null]);
  });

  it("browser: menunggu Clerk siap; tanpa Clerk atau tanpa sesi berarti tamu", async () => {
    expect(await clientToken()).toBeNull();
    const load = vi.fn(async () => {});
    vi.stubGlobal("window", { Clerk: { load } });
    expect(await clientToken()).toBeNull();
    expect(load).toHaveBeenCalledOnce();
    vi.stubGlobal("window", { Clerk: { load, session: { getToken: async () => "t2" } } });
    const f = net({ "POST /api/checkout": { ok: true } });
    await clientApi("/api/checkout", { body: { a: 1 } });
    expect(f.calls[0]).toMatchObject({ token: "Bearer t2", body: { a: 1 } });
  });
});

describe("requireUser", () => {
  const astro = (token: string | null) => ({ locals: locals(token), url: new URL("http://toko.test/orders/3?a=1&b=2"), redirect: (to: string) => to }) as any;
  it("tamu dialihkan ke halaman masuk dan kembali ke halaman semula", () => {
    expect(requireUser(astro(null))).toBe("/sign-in?redirect_url=%2Forders%2F3%3Fa%3D1%26b%3D2");
    expect(requireUser(astro("t"))).toBeUndefined();
  });
});

describe("data menu dan beranda", () => {
  it("kategori diambil sekali per permintaan halaman", async () => {
    const f = net({ "GET /api/categories": { items: [{ slug: "kaos" }], total: 1 } });
    const l = locals();
    expect(await getCategories(l)).toEqual([{ slug: "kaos" }]);
    await getCategories(l);
    expect(f.calls.length).toBe(1);
    expect(categoryHref("kaos & topi")).toBe("/products?category=kaos+%26+topi");
  });

  it("API mati: halaman tetap tampil tanpa kategori dan banner", async () => {
    net({ "GET /api/categories": fail(500, "internal_error", "x"), "GET /api/banners": fail(500, "internal_error", "x") });
    expect(await getCategories(locals())).toEqual([]);
    const b = await getBanners(locals());
    expect(Object.values(b).every((v) => v.length === 0)).toBe(true);
    expect(Object.keys(b)).toContain("hero");
  });
});
