import { describe, expect, it } from "vitest";
import { ApiError, apiFetch } from "./api";

const reply = (status: number, body?: string): typeof fetch =>
  (async () => new Response(body, { status })) as unknown as typeof fetch;

async function failure(p: Promise<unknown>): Promise<ApiError> {
  try {
    await p;
  } catch (e) {
    return e as ApiError;
  }
  throw new Error("seharusnya melempar");
}

describe("apiFetch", () => {
  it("mengirim token dan body JSON", async () => {
    let seen: { url: string; init: RequestInit } | undefined;
    const fetchImpl = (async (url: string, init: RequestInit) => {
      seen = { url, init };
      return new Response('{"ok":true}', { status: 200 });
    }) as unknown as typeof fetch;
    const out = await apiFetch<{ ok: boolean }>("http://api/", "/api/x", { body: { a: 1 }, token: "tok", fetchImpl });
    expect(out.ok).toBe(true);
    expect(seen?.url).toBe("http://api/api/x");
    expect(seen?.init.method).toBe("POST");
    const h = seen?.init.headers as Record<string, string>;
    expect(h.Authorization).toBe("Bearer tok");
    expect(h["Content-Type"]).toBe("application/json");
    expect(seen?.init.body).toBe('{"a":1}');
  });

  it("tanpa token tidak mengirim Authorization", async () => {
    let h: Record<string, string> = {};
    const fetchImpl = (async (_u: string, init: RequestInit) => {
      h = init.headers as Record<string, string>;
      return new Response("{}", { status: 200 });
    }) as unknown as typeof fetch;
    await apiFetch("http://api", "/x", { fetchImpl });
    expect(h.Authorization).toBeUndefined();
  });

  it("204 mengembalikan undefined", async () => {
    expect(await apiFetch("http://api", "/x", { method: "DELETE", fetchImpl: reply(204) })).toBeUndefined();
  });

  it("non-2xx menjadi ApiError dengan kode dan details", async () => {
    const body = '{"error":{"code":"out_of_stock","message":"Stok tidak mencukupi","details":{"items":[1]}}}';
    const err = await failure(apiFetch("http://api", "/x", { fetchImpl: reply(409, body) }));
    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(409);
    expect(err.code).toBe("out_of_stock");
    expect(err.message).toBe("Stok tidak mencukupi");
    expect(err.details).toEqual({ items: [1] });
    const e401 = await failure(apiFetch("http://api", "/x", { fetchImpl: reply(401, '{"error":{"code":"unauthorized","message":"Login dulu"}}') }));
    expect(e401.status).toBe(401);
    expect(e401.code).toBe("unauthorized");
  });

  it("body bukan JSON tetap ApiError unknown", async () => {
    const err = await failure(apiFetch("http://api", "/x", { fetchImpl: reply(502, "<html>Bad Gateway</html>") }));
    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(502);
    expect(err.code).toBe("unknown");
    const ok = await failure(apiFetch("http://api", "/x", { fetchImpl: reply(200, "<html>") }));
    expect(ok).toBeInstanceOf(ApiError);
  });
});
