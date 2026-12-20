import { defineConfig } from "astro/config";
import node from "@astrojs/node";
import svelte from "@astrojs/svelte";
import clerk from "@clerk/astro";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  output: "server",
  adapter: node({ mode: "standalone" }),
  integrations: [clerk(), svelte()],
  vite: { plugins: [tailwindcss()], ssr: { noExternal: ["@core/shared"] } },
  server: { port: 4322 },
});
