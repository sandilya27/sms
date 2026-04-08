import type { MetadataRoute } from "next";

export const dynamic = "force-dynamic";

export const sitePages = ["/", "/features", "/security", "/apply"];

export default function sitemap(): MetadataRoute.Sitemap {
  const site = process.env.WEB_ORIGIN ?? "http://localhost:3000";
  return sitePages.map((p) => ({ url: site + p }));
}
