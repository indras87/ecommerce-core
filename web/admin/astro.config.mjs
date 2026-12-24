import { defineConfig } from "astro/config";
import node from "@astrojs/node";
import svelte from "@astrojs/svelte";
import clerk from "@clerk/astro";
import { idID } from "@clerk/localizations";
import tailwindcss from "@tailwindcss/vite";

const localization = {
  ...idID,
  formFieldInputPlaceholder__emailAddress_username: "nama@email.com",
  formFieldInputPlaceholder__password: "Kata sandi",
  signIn: { ...idID.signIn, start: { ...idID.signIn?.start, title: "Masuk ke admin", subtitle: "Kelola order, produk, dan retur." } },
};

export default defineConfig({
  output: "server",
  // Di belakang proxy, host publik harus dipercaya agar URL dan redirect benar (SITE_HOST diisi saat build).
  security: { allowedDomains: process.env.SITE_HOST ? [{ hostname: process.env.SITE_HOST, protocol: "https" }] : [] },
  adapter: node({ mode: "standalone" }),
  integrations: [clerk({ localization }), svelte()],
  vite: { plugins: [tailwindcss()], ssr: { noExternal: ["@core/shared"] } },
  server: { port: 4322 },
  devToolbar: { enabled: false }, // menutupi bar navigasi bawah saat mencoba tampilan ponsel
});
