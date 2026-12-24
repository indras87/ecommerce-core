import type { APIRoute } from "astro";
import { robotsTxt } from "../lib/seo";

export const GET: APIRoute = () => new Response(robotsTxt(import.meta.env.PUBLIC_SITE_URL ?? ""), { headers: { "Content-Type": "text/plain; charset=utf-8" } });
