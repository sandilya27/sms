export { cn } from "cn"

/** Names or numbers typed on separate lines or between commas. */
export const splitList = (typed: unknown) => String(typed ?? "").split(/[\n,]+/).map((s) => s.trim()).filter(Boolean);
