import svelte from "@astrojs/svelte";
import { getViteConfig } from "astro/config";

// configFile: false supaya tes tidak butuh Clerk atau .env; cukup Astro dan Svelte.
export default getViteConfig(
  {
    resolve: { conditions: ["browser"] }, // versi Svelte untuk browser
    test: {
      include: ["src/**/*.test.ts"],
      env: { PUBLIC_API_URL: "http://api.test", API_URL: "http://api.test", PUBLIC_CLOUDINARY_CLOUD_NAME: "demo", PUBLIC_CLOUDINARY_UPLOAD_PRESET: "uji" },
    },
  } as object,
  { configFile: false, integrations: [svelte()] },
);
