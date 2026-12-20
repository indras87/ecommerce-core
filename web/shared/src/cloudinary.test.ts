import { describe, expect, it } from "vitest";
import { uploadToCloudinary } from "./cloudinary";

const opts = { cloudName: "demo", uploadPreset: "unsigned" };

describe("uploadToCloudinary", () => {
  it("mengembalikan secure_url dan mengirim FormData", async () => {
    let seen: { url: string; body: unknown } | undefined;
    const fetchImpl = (async (url: string, init: RequestInit) => {
      seen = { url, body: init.body };
      return new Response('{"secure_url":"https://res.cloudinary.com/demo/image/upload/a.jpg"}', { status: 200 });
    }) as unknown as typeof fetch;
    const url = await uploadToCloudinary(new File(["x"], "a.jpg", { type: "image/jpeg" }), { ...opts, fetchImpl });
    expect(url).toBe("https://res.cloudinary.com/demo/image/upload/a.jpg");
    expect(seen?.url).toBe("https://api.cloudinary.com/v1_1/demo/image/upload");
    expect(seen?.body).toBeInstanceOf(FormData);
    expect((seen?.body as FormData).get("upload_preset")).toBe("unsigned");
  });

  it("menolak file 6 MB dan non-gambar tanpa memanggil fetch", async () => {
    let called = false;
    const fetchImpl = (async () => {
      called = true;
      return new Response("{}");
    }) as unknown as typeof fetch;
    const big = new File([new Uint8Array(6 * 1024 * 1024)], "big.jpg", { type: "image/jpeg" });
    await expect(uploadToCloudinary(big, { ...opts, fetchImpl })).rejects.toThrow("5 MB");
    await expect(uploadToCloudinary(new File(["x"], "a.txt", { type: "text/plain" }), { ...opts, fetchImpl })).rejects.toThrow("gambar");
    expect(called).toBe(false);
  });

  it("error server menjadi pesan Indonesia", async () => {
    const fetchImpl = (async () => new Response('{"error":{"message":"x"}}', { status: 400 })) as unknown as typeof fetch;
    await expect(uploadToCloudinary(new File(["x"], "a.jpg", { type: "image/jpeg" }), { ...opts, fetchImpl })).rejects.toThrow("Gagal mengunggah");
  });
});
