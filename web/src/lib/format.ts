import type { Schemas } from "./api";

/** "5 A" becomes "Class 5 A", but "LKG A" stays as it is. */
export const className = (name: string) => (/^\d/.test(name) ? "Class " + name : name);

export const showDate = (iso: string) =>
  iso && new Date(iso).toLocaleDateString("en-IN", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" });

/** +919845012345 becomes +91 98450 12345. */
export const showPhone = (p: string) => p.replace(/^(\+91)(\d{5})(\d{5})$/, "$1 $2 $3");

/** Today's date in India, as 2026-02-16. */
export const today = () => new Date().toLocaleDateString("en-CA", { timeZone: "Asia/Kolkata" });

/** Moves a date such as 2026-02-16 by some days. */
export function addDays(iso: string, days: number) {
  const d = new Date(iso);
  d.setUTCDate(d.getUTCDate() + days);
  return d.toISOString().slice(0, 10);
}

/** "Mon, 16 Feb 2026" */
export const showDay = (iso: string) =>
  new Date(iso).toLocaleDateString("en-IN", { weekday: "short", day: "numeric", month: "short", year: "numeric", timeZone: "UTC" });

/** A date from the address bar, or today if it isn't one. */
export function dateFrom(value: unknown) {
  const v = String(value ?? "");
  return /^\d{4}-\d\d-\d\d$/.test(v) && !isNaN(Date.parse(v)) ? v : today();
}

/** "09:15" becomes "9:15 am". */
export function showTime(t: string) {
  const [h, m] = t.split(":");
  return `${+h % 12 || 12}:${m} ${+h < 12 ? "am" : "pm"}`;
}

export const dayNames = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

export const leaveKinds = [
  { value: "sick", label: "Sick" }, { value: "casual", label: "Casual" }, { value: "earned", label: "Earned" },
  { value: "family", label: "Family" }, { value: "other", label: "Other" },
];

/** The running year, or else the most recent one. */
export function currentYear(years: Schemas["AcademicYear"][]) {
  const now = today();
  return years.find((y) => y.startsOn <= now && now <= y.endsOn) ?? years[0];
}

export const states = [
  "Andaman and Nicobar Islands", "Andhra Pradesh", "Arunachal Pradesh", "Assam", "Bihar", "Chandigarh", "Chhattisgarh",
  "Dadra and Nagar Haveli and Daman and Diu", "Delhi", "Goa", "Gujarat", "Haryana", "Himachal Pradesh", "Jammu and Kashmir",
  "Jharkhand", "Karnataka", "Kerala", "Ladakh", "Lakshadweep", "Madhya Pradesh", "Maharashtra", "Manipur", "Meghalaya", "Mizoram",
  "Nagaland", "Odisha", "Puducherry", "Punjab", "Rajasthan", "Sikkim", "Tamil Nadu", "Telangana", "Tripura", "Uttar Pradesh",
  "Uttarakhand", "West Bengal",
].map((s) => ({ value: s, label: s }));
