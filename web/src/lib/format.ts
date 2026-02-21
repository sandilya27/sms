import type { Schemas } from "./api";

/** "5 A" becomes "Class 5 A", but "LKG A" stays as it is. */
export const className = (name: string) => (/^\d/.test(name) ? "Class " + name : name);

export const showDate = (iso: string) =>
  iso && new Date(iso).toLocaleDateString("en-IN", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" });

/** +919845012345 becomes +91 98450 12345. */
export const showPhone = (p: string) => p.replace(/^(\+91)(\d{5})(\d{5})$/, "$1 $2 $3");

/** Today's date in India, as 2026-02-16. */
export const today = () => new Date().toLocaleDateString("en-CA", { timeZone: "Asia/Kolkata" });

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
