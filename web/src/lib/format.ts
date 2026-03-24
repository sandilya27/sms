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

/** A moment in India: "Mon, 2 Mar 2026, 10:30 am". */
export const showWhen = (at: string) =>
  new Date(at).toLocaleString("en-IN", { weekday: "short", day: "numeric", month: "short", year: "numeric", hour: "numeric", minute: "2-digit", timeZone: "Asia/Kolkata" });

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

const money = new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR", trailingZeroDisplay: "stripIfInteger" });

/** Amounts are whole paise everywhere: 12500050 is shown as ₹1,25,000.50. */
export const rupees = (paise: number) => money.format(paise / 100);

/** An amount to start a field with: 1250.50. */
export const plainRupees = (paise: number) => (paise / 100).toFixed(paise % 100 ? 2 : 0);

/** What someone typed, such as 1,25,000.50, in paise. The input's `pattern` has already checked it. */
export const toPaise = (typed: string) => Math.round(Number(typed.replace(/[₹,\s]/g, "")) * 100);

export const paymentMethods = [
  { value: "cash", label: "Cash" }, { value: "upi", label: "UPI" }, { value: "bank_transfer", label: "Bank transfer" },
  { value: "cheque", label: "Cheque" }, { value: "card", label: "Card" },
];
export const methodName = (m: string) => paymentMethods.find((p) => p.value === m)?.label ?? "Online";

/** Moves a month such as 2026-02. */
export const addMonths = (month: string, by: number) => new Date(Date.UTC(+month.slice(0, 4), +month.slice(5) - 1 + by, 1)).toISOString().slice(0, 7);

/** A month from the address bar, or this one if it isn't one. */
export const monthFrom = (value: unknown) => (/^20\d\d-(0[1-9]|1[0-2])$/.test(String(value ?? "")) ? String(value) : today().slice(0, 7));

export const showMonth = (month: string) => new Date(month + "-01").toLocaleDateString("en-IN", { month: "long", year: "numeric", timeZone: "UTC" });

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
