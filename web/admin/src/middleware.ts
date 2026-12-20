import { clerkMiddleware } from "@clerk/astro/server";

// Lapisan pertama saja (pencocokan path polos). Otorisasi sebenarnya ada di guardAdmin pada tiap halaman.
export const onRequest = clerkMiddleware((auth, context) => {
  const { pathname } = new URL(context.request.url);
  if (pathname === "/unauthorized" || pathname.startsWith("/sign-in")) return;
  const a = auth();
  if (!a.isAuthenticated) return a.redirectToSignIn();
});
