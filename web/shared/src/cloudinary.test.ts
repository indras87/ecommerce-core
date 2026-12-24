import { afterEach, describe, expect, it, vi } from "vitest";
import { UploadNetworkError, uploadText, uploadToCloudinary } from "./cloudinary";
import { deferred, fakeApi, image } from "./testing";

const opts = { cloudName: "demo", uploadPreset: "unsigned" };
const CLOUD = "POST /v1_1/demo/image/upload";
const ok = { secure_url: "https://res.cloudinary.com/demo/image/upload/a.jpg" };
function net(reply: unknown) {
  const fake = fakeApi({ [CLOUD]: reply });
  vi.stubGlobal("XMLHttpRequest", fake.XMLHttpRequest);
  return fake;
}
afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

describe("uploadToCloudinary", () => {
  it("mengembalikan secure_url dan mengirim FormData", async () => {
    const fake = net(ok);
    expect(await uploadToCloudinary(image("a.jpg"), opts)).toBe(ok.secure_url);
    expect(fake.calls[0].body).toBeInstanceOf(FormData);
    expect(fake.calls[0].body.get("upload_preset")).toBe("unsigned");
  });

  it("menolak file 6 MB dan non-gambar tanpa mengirim apa pun", async () => {
    const fake = net(ok);
    await expect(uploadToCloudinary(image("big.jpg", 6 * 1024 * 1024), opts)).rejects.toThrow("5 MB");
    await expect(uploadToCloudinary(new File(["x"], "a.txt", { type: "text/plain" }), opts)).rejects.toThrow("gambar");
    expect(fake.calls).toEqual([]);
  });

  it("alamat wilayah lain dipakai; kosong kembali ke alamat utama", async () => {
    const open = vi.spyOn(net(ok).XMLHttpRequest.prototype, "open");
    for (const apiHost of ["api-ap.cloudinary.com", ""]) await uploadToCloudinary(image("a.jpg"), { ...opts, apiHost });
    expect(open.mock.calls.map((c) => new URL(String(c[1])).host)).toEqual(["api-ap.cloudinary.com", "api.cloudinary.com"]);
  });

  it("melaporkan kemajuan; koneksi lambat yang masih jalan tidak diputus", async () => {
    vi.useFakeTimers();
    const wait = deferred<object>();
    const fake = net(() => wait.promise);
    const seen: number[] = [];
    const done = uploadToCloudinary(image("a.jpg"), { ...opts, onProgress: (p) => seen.push(p) });
    for (const p of [10, 55.9, 100]) {
      vi.advanceTimersByTime(25_000);
      fake.progress(0, p);
    }
    wait.resolve(ok);
    expect(await done).toBe(ok.secure_url);
    expect(seen).toEqual([10, 55, 100]);
    expect(vi.getTimerCount(), "pengatur waktu dibersihkan").toBe(0);
  });

  it("server tidak merespons: berhenti setelah 30 detik tanpa kemajuan", async () => {
    vi.useFakeTimers();
    net(() => deferred<object>().promise);
    const failed = uploadToCloudinary(image("a.jpg"), opts).catch((e) => e);
    vi.advanceTimersByTime(30_000);
    const e = await failed;
    expect(e).toBeInstanceOf(UploadNetworkError);
    expect(e.message).toContain("Server foto tidak merespons");
  });

  it("koneksi putus dibedakan dari foto yang ditolak", async () => {
    net(() => {
      throw new TypeError("network");
    });
    await expect(uploadToCloudinary(image("a.jpg"), opts)).rejects.toBeInstanceOf(UploadNetworkError);
    for (const reply of [new Response('{"error":{"message":"x"}}', { status: 400 }), new Response("<html>"), {}]) {
      net(reply);
      const e = await uploadToCloudinary(image("a.jpg"), opts).catch((x) => x);
      expect(e.message).toBe("Gagal mengunggah gambar");
      expect(e).not.toBeInstanceOf(UploadNetworkError);
    }
  });
});

it("uploadText: 100% berarti server masih memproses", () => {
  expect([0, 1, 99, 100].map(uploadText)).toEqual(["Menghubungkan…", "1%", "99%", "Memproses…"]);
});
