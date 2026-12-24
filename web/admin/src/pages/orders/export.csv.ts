// Browser tidak bisa menyertakan token di tautan unduhan, jadi file dilewatkan server admin.
import type { APIRoute } from "astro";
import { guardAdmin } from "../../lib/guard";

export const GET: APIRoute = async (context) => {
  const denied = guardAdmin(context as unknown as Parameters<typeof guardAdmin>[0]);
  if (denied) return denied;
  const q = new URLSearchParams();
  for (const key of ["from", "to", "status", "q"]) {
    const v = context.url.searchParams.get(key);
    if (v) q.set(key, v);
  }
  const res = await fetch(`${import.meta.env.API_URL.replace(/\/+$/, "")}/api/admin/orders/export?${q}`, {
    headers: { Authorization: `Bearer ${await context.locals.auth().getToken()}` },
  });
  if (!res.ok) {
    const message = await res.json().then((j) => j.error?.message, () => null);
    return new Response(message ?? "Gagal mengekspor pesanan", { status: res.status, headers: { "Content-Type": "text/plain; charset=utf-8" } });
  }
  return new Response(res.body, { headers: { "Content-Type": res.headers.get("Content-Type") ?? "text/csv", "Content-Disposition": res.headers.get("Content-Disposition") ?? "attachment" } });
};
