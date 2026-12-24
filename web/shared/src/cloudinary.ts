export const MAX_UPLOAD_BYTES = 5 * 1024 * 1024;
/** Tanpa kemajuan selama ini berarti server foto tidak terjangkau. Koneksi lambat yang masih jalan tidak diputus. */
const IDLE_MS = 30_000;

export interface UploadOptions {
  cloudName: string;
  uploadPreset: string;
  /** Alamat API wilayah lain, mis. api-ap.cloudinary.com. */
  apiHost?: string;
  /** Persen data yang sudah terkirim, 0–100. Pada 100 server masih memproses fotonya. */
  onProgress?: (percent: number) => void;
}

/** Server foto tidak terjangkau; foto berikutnya hampir pasti gagal juga. */
export class UploadNetworkError extends Error {}

/** Tulisan di samping bar unggah. */
export const uploadText = (percent: number): string => (percent <= 0 ? "Menghubungkan…" : percent >= 100 ? "Memproses…" : `${percent}%`);

/** Unggah gambar ke Cloudinary (unsigned) dan kembalikan secure_url. */
export async function uploadToCloudinary(file: File, opts: UploadOptions): Promise<string> {
  if (!file.type.startsWith("image/")) throw new Error("File harus berupa gambar");
  if (file.size > MAX_UPLOAD_BYTES) throw new Error("Ukuran gambar maksimal 5 MB");
  const form = new FormData();
  form.append("file", file);
  form.append("upload_preset", opts.uploadPreset);
  const res = await send(`https://${opts.apiHost || "api.cloudinary.com"}/v1_1/${encodeURIComponent(opts.cloudName)}/image/upload`, form, opts.onProgress);
  let url: string | undefined;
  try {
    url = (JSON.parse(res.body) as { secure_url?: string }).secure_url;
  } catch {
    // Jawaban bukan JSON: ditangani sebagai gagal di bawah.
  }
  if (res.status !== 200 || !url) throw new Error("Gagal mengunggah gambar");
  return url;
}

/** XMLHttpRequest, bukan fetch: fetch tidak melaporkan kemajuan pengiriman. */
function send(url: string, form: FormData, onProgress?: (percent: number) => void) {
  return new Promise<{ status: number; body: string }>((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    let timer: ReturnType<typeof setTimeout>;
    const waitMore = () => {
      clearTimeout(timer);
      timer = setTimeout(() => {
        reject(new UploadNetworkError("Server foto tidak merespons. Coba lagi nanti."));
        xhr.abort();
      }, IDLE_MS);
    };
    xhr.upload.onprogress = (e) => {
      waitMore();
      if (e.lengthComputable) onProgress?.(Math.floor((e.loaded / e.total) * 100));
    };
    xhr.onload = () => resolve({ status: xhr.status, body: xhr.responseText });
    xhr.onerror = () => reject(new UploadNetworkError("Gagal mengunggah gambar. Periksa koneksi Anda."));
    xhr.onloadend = () => clearTimeout(timer);
    xhr.open("POST", url);
    waitMore();
    xhr.send(form);
  });
}
