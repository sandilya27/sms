import { Share } from "@/components/reports";
import { Mark, Tag, type AttendanceMark } from "@/components/ui/status";

// Small pieces of the product, made with its own components. Every name and amount is invented.

const sheet = "overflow-clip rounded-lg border bg-paper text-sm";
const head = "border-b bg-wash px-4 py-2.5 font-semibold";
const row = "flex items-center justify-between gap-4 border-b px-4 py-2.5 last:border-0";

export function BusStops() {
  return (
    <div className={sheet}>
      <p className={head}>Route 1, Koramangala</p>
      <ol className="px-4 pt-3 pb-1">
        {[["Sony World Signal", "7:20 am", "4 students"], ["Jyoti Nivas College", "7:30 am", "4 students"], ["Forum Mall", "7:40 am", "3 students"]].map(([stop, time, n], i) => (
          <li key={stop} className="relative flex justify-between gap-4 pb-4 pl-7">
            {i < 2 && <span aria-hidden className="absolute top-3 bottom-0 left-[6px] w-0.5 bg-school-light" />}
            <span aria-hidden className="absolute top-1 left-0 size-3.5 rounded-full border-3 border-school bg-paper" />
            <span><span className="font-medium">{stop}</span><span className="block text-ink-soft">{n}</span></span><span>{time}</span>
          </li>
        ))}
      </ol>
    </div>
  );
}

const pupils: [string, AttendanceMark][] = [["Aarav Nair", "present"], ["Dev Patel", "absent"], ["Ishita Thomas", "present"], ["Priya Thomas", "late"]];

export function Register() {
  return (
    <div className={sheet}>
      <p className={head}>Class 5 A</p>
      <ul>{pupils.map(([name, mark]) => <li key={name} className={row}><span className="font-medium">{name}</span><Mark value={mark} /></li>)}</ul>
    </div>
  );
}

export function Cover() {
  return (
    <div className={sheet}>
      <p className={head}>Lessons to cover</p>
      <ul>
        <li className={row}><span><span className="font-medium">Period 2, Class 5 A</span><span className="block text-ink-soft">English, usually Daniel Roy</span></span><Tag tone="good">Lakshmi Pillai</Tag></li>
        <li className={row}><span><span className="font-medium">Period 5, Class 6 B</span><span className="block text-ink-soft">English, usually Daniel Roy</span></span><Tag tone="warn">Choose a teacher</Tag></li>
      </ul>
    </div>
  );
}

export function Invoice() {
  return (
    <div className={sheet}>
      <p className={head}>Quarter 4, Aarav Nair</p>
      <ul>{[["Tuition", "₹14,250"], ["Activities and labs", "₹1,200"], ["Transport", "₹2,400"]].map(([name, amount]) => <li key={name} className={row}>{name}<span>{amount}</span></li>)}</ul>
      <p className="m-3 flex items-baseline justify-between rounded-md bg-school-wash px-4 py-3 font-semibold">Left to pay<span className="text-xl">₹17,850</span></p>
    </div>
  );
}

export function Marks() {
  return (
    <div className={sheet}>
      <p className={head}>Half-yearly, Class 5 A</p>
      <ul>{[["Ananya Patel", "Mathematics", "91", "A1"], ["Kabir Sharma", "Mathematics", "68", "B2"], ["Sana Bose", "Mathematics", "77", "B1"]].map(([name, subject, mark, grade]) => <li key={name} className={row}><span><span className="font-medium">{name}</span><span className="block text-ink-soft">{subject}</span></span><span className="flex items-center gap-4"><span>{mark} of 100</span><span className="w-6 text-right font-semibold">{grade}</span></span></li>)}</ul>
    </div>
  );
}

export function Report() {
  return (
    <div className={sheet}>
      <p className={head}>Attendance this year</p>
      <ul>{([["Class 5 A", 94.2], ["Class 5 B", 91.7], ["Class 6 A", 88.3]] as const).map(([name, percent]) => <li key={name} className={row}><span className="font-medium whitespace-nowrap">{name}</span><Share percent={percent} className="flex-1" /></li>)}</ul>
    </div>
  );
}
