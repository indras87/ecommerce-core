import { defineConfig } from "astro/config";
import node from "@astrojs/node";
import svelte from "@astrojs/svelte";
import clerk from "@clerk/astro";
import { idID } from "@clerk/localizations";
import tailwindcss from "@tailwindcss/vite";

// Formulir Clerk mengikuti tema Promo. Tata letak diatur di sini, gaya tiap elemen di .auth (src/styles/global.css).
const appearance = {
  options: {
    elevation: "flush", // tanpa kotak kartu; "raised" untuk mengembalikannya
    socialButtonsPlacement: "top", // atau "bottom": tombol Google dan lainnya di bawah kolom isian
    logoPlacement: "none",
  },
  variables: { colorPrimary: "#141c46", colorForeground: "#161a2f", borderRadius: "0.375rem", fontFamily: '"Figtree Variable", sans-serif' },
  elements: { rootBox: { width: "100%" }, cardBox: { width: "100%", maxWidth: "100%" } },
};

// Teks yang belum diterjemahkan paket Clerk, dan judul tanpa nama aplikasi dari dashboard Clerk.
const localization = {
  ...idID,
  formFieldInputPlaceholder__emailAddress: "nama@email.com",
  formFieldInputPlaceholder__emailAddress_username: "nama@email.com",
  formFieldInputPlaceholder__firstName: "Nama depan",
  formFieldInputPlaceholder__lastName: "Nama belakang",
  formFieldInputPlaceholder__password: "Kata sandi",
  formFieldInputPlaceholder__signUpPassword: "Buat kata sandi",
  signIn: { ...idID.signIn, start: { ...idID.signIn?.start, title: "Masuk", subtitle: "Lihat pesanan, lacak resi, dan ajukan retur." } },
  signUp: { ...idID.signUp, start: { ...idID.signUp?.start, title: "Buat akun", titleCombined: "Buat akun", subtitle: "Isi data berikut untuk mulai belanja.", subtitleCombined: "Isi data berikut untuk mulai belanja." } },
};

export default defineConfig({
  output: "server",
  // Di belakang proxy, host publik harus dipercaya agar URL dan redirect benar (SITE_HOST diisi saat build).
  security: { allowedDomains: process.env.SITE_HOST ? [{ hostname: process.env.SITE_HOST, protocol: "https" }] : [] },
  adapter: node({ mode: "standalone" }),
  integrations: [clerk({ localization, appearance }), svelte()],
  vite: { plugins: [tailwindcss()], ssr: { noExternal: ["@core/shared"] } },
  server: { port: 4321 },
  devToolbar: { enabled: false }, // menutupi bar navigasi bawah saat mencoba tampilan ponsel
});
