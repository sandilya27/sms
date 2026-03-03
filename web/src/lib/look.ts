import type { Schemas } from "./api";

export const schoolColours = ["bottle", "maroon", "navy", "royal", "plum", "teal", "rust", "slate"] as const;

export type Look = Pick<Schemas["Look"], "colours"> & Partial<Schemas["Look"]>;

/** Attributes that dress everything inside an element in a school's look. */
export const lookOf = ({ colours, menu, corners }: Look) => ({
  "data-colours": colours[0] === "#" ? "own" : colours,
  "data-menu": menu,
  "data-corners": corners,
  style: colours[0] === "#" ? ({ "--pick": colours } as React.CSSProperties) : undefined,
});

export const logoUrl = (hash: string) => `/api/v1/logos/${hash}`;

/** "St. Mary's High School" becomes "SM". */
export function initials(name: string) {
  const words = name.replace(/[^\p{L}\p{N}\s]/gu, "").split(/\s+/).filter(Boolean);
  return ((words[0]?.[0] ?? "") + (words[1]?.[0] ?? "")).toUpperCase();
}
