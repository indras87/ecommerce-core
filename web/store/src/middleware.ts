import { clerkMiddleware } from "@clerk/astro/server";
import { reportError } from "@core/shared";
import { sequence } from "astro:middleware";

export const onRequest = sequence(async (context, next) => {
  try {
    return await next();
  } catch (e) {
    void reportError(process.env.SENTRY_DSN, e, context.url.pathname);
    throw e;
  }
}, clerkMiddleware());
