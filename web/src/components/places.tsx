/** Seats or beds: a bar of what is taken, with the numbers in words. */
export function Places({ taken, of, what }: { taken: number; of: number; what: string }) {
  const free = of - taken;
  return (
    <span className="grid w-full max-w-44 gap-1.5">
      <span><span className="font-semibold">{of === 0 ? `No ${what}` : free === 0 ? "Full" : `${free} free`}</span>{of > 0 && <span className="text-ink-soft"> of {of} {what}</span>}</span>
      <span aria-hidden className="h-1.5 overflow-hidden rounded-full bg-rule"><span className="block h-full rounded-full bg-school" style={{ width: `${of ? (taken / of) * 100 : 0}%` }} /></span>
    </span>
  );
}
