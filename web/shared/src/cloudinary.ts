export const MAX_UPLOAD_BYTES = 5 * 1024 * 1024;

export interface UploadOptions {
  cloudName: string;
  uploadPreset: string;
  fetchImpl?: typeof fetch;
}

/** Unggah gambar ke Cloudinary (unsigned) dan kembalikan secure_url. */
export async function uploadToCloudinary(file: File, opts: UploadOptions): Promise<string> {
  if (!file.type.startsWith("image/")) throw new Error("File harus berupa gambar");
  if (file.size > MAX_UPLOAD_BYTES) throw new Error("Ukuran gambar maksimal 5 MB");
  const form = new FormData();
  form.append("file", file);
  form.append("upload_preset", opts.uploadPreset);
  const f = opts.fetchImpl ?? fetch;
  let res: Response;
  try {
    res = await f(`https://api.cloudinary.com/v1_1/${encodeURIComponent(opts.cloudName)}/image/upload`, { method: "POST", body: form });
  } catch {
    throw new Error("Gagal mengunggah gambar. Periksa koneksi Anda.");
  }
  const json = (await res.json().catch(() => null)) as { secure_url?: string } | null;
  if (!res.ok || !json?.secure_url) throw new Error("Gagal mengunggah gambar");
  return json.secure_url;
}
