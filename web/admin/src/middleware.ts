import { clerkMiddleware } from "@clerk/astro/server";
import { reportError } from "@core/shared";
import { sequence } from "astro:middleware";

// Lapisan pertama saja (pencocokan path polos). Otorisasi sebenarnya ada di guardAdmin pada tiap halaman.
const clerk = clerkMiddleware((auth, context) => {
  const { pathname } = new URL(context.request.url);
  if (pathname === "/unauthorized" || pathname.startsWith("/sign-in")) return;
  const a = auth();
  if (!a.isAuthenticated) return a.redirectToSignIn();
});

export const onRequest = sequence(async (context, next) => {
  try {
    return await next();
  } catch (e) {
    void reportError(process.env.SENTRY_DSN, e, context.url.pathname);
    throw e;
  }
}, clerk);
