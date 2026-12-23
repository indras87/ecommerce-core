import { defineConfig } from "astro/config";
import node from "@astrojs/node";
import svelte from "@astrojs/svelte";
import clerk from "@clerk/astro";
import { idID } from "@clerk/localizations";
import tailwindcss from "@tailwindcss/vite";

// Formulir Clerk mengikuti tema Promo (lihat src/styles/global.css).
const appearance = {
  variables: { colorPrimary: "#141c46", colorForeground: "#161a2f", borderRadius: "0.375rem", fontFamily: '"Figtree Variable", sans-serif' },
  elements: { rootBox: { maxWidth: "100%" }, cardBox: { boxShadow: "none", width: "25rem", maxWidth: "100%" } },
};

export default defineConfig({
  output: "server",
  adapter: node({ mode: "standalone" }),
  integrations: [clerk({ localization: idID, appearance }), svelte()],
  vite: { plugins: [tailwindcss()], ssr: { noExternal: ["@core/shared"] } },
  server: { port: 4321 },
});
