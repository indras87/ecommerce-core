import { expect, it, vi } from "vitest";
import { reportError, scrub } from "./report";

it("scrub membuang email dan telepon", () => {
  expect(scrub("gagal rani@x.id 0812-3456-7890 order 12")).toBe("gagal [email] [telepon] order 12");
});

it("reportError: DSN kosong diam; terisi mengirim envelope; kegagalan tidak dilempar", async () => {
  const f = vi.fn(async () => new Response());
  await reportError("", new Error("x"), "/a", f as typeof fetch);
  expect(f).not.toHaveBeenCalled();
  await reportError("https://kunci@pantau.test/42", new Error("tolak a@b.id"), "/a", f as typeof fetch);
  const [url, init] = f.mock.calls[0] as unknown as [string, RequestInit];
  expect(url).toBe("https://pantau.test/api/42/envelope/");
  expect(String(init.body)).toContain("tolak [email]");
  await reportError("https://kunci@pantau.test/42", "x", "/a", (async () => { throw new Error("mati"); }) as typeof fetch);
});
