import type { AstroGlobal } from "astro";

// Lapisan otorisasi utama: dipanggil di baris pertama frontmatter setiap halaman admin.
// Backend tetap memeriksa role di setiap endpoint admin (403); ini hanya untuk pengalaman pengguna.
export function guardAdmin(Astro: AstroGlobal): Response | undefined {
  const a = Astro.locals.auth();
  if (!a.isAuthenticated) return a.redirectToSignIn();
  const role = a.sessionClaims?.metadata?.role;
  if (role !== "admin") return Astro.redirect("/unauthorized");
}
