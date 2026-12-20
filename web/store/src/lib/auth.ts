import type { AstroGlobal } from "astro";

/** Halaman yang butuh login: `const denied = requireUser(Astro); if (denied) return denied;` */
export function requireUser(Astro: AstroGlobal): Response | undefined {
  if (Astro.locals.auth().isAuthenticated) return;
  const { pathname, search } = Astro.url;
  return Astro.redirect("/sign-in?redirect_url=" + encodeURIComponent(pathname + search));
}
