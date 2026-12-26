// Build khusus demo statis: Clerk diganti tiruan yang selalu "sudah masuk". Konfigurasi produksi tidak berubah.
import { fileURLToPath } from "node:url";
import svelte from "@astrojs/svelte";
import base from "../astro.config.mjs";

const stub = (file) => fileURLToPath(new URL(`./demo-clerk/${file}`, import.meta.url));

export default {
  ...base,
  integrations: [svelte()],
  vite: {
    ...base.vite,
    resolve: { alias: { "@clerk/astro/server": stub("server.mjs"), "@clerk/astro/components": stub("index.ts") } },
  },
};
