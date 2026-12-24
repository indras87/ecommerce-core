import { tick } from "svelte";

/** Tombol simpan ada di bar atas, jadi kolom yang salah bisa berada di luar layar. Gulir ke sana. */
export async function revealError(): Promise<void> {
  await tick();
  document.querySelector("form .field-error, form [role=alert]")?.scrollIntoView({ block: "center" });
}
