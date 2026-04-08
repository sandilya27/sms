import type { MetadataRoute } from "next";
import { sitePages } from "./sitemap";

export const dynamic = "force-dynamic"; // the address is known only once it runs

/** Search engines may list the public site, and nothing behind a sign-in. */
export default function robots(): MetadataRoute.Robots {
  const site = process.env.WEB_ORIGIN ?? "http://localhost:3000";
  return { rules: { userAgent: "*", allow: sitePages.map((p) => `${p}$`).concat("/_next/"), disallow: "/" }, sitemap: `${site}/sitemap.xml` };
}
