import Link from "next/link";
import { CaretLeftIcon, CaretRightIcon } from "@/components/icons";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { addDays } from "@/lib/format";

/** Moves a page between dates. The date is in the address, so it can be shared and reloaded. */
export function DayNav({ path, date, max, name = "date", step = 1 }: { path: string; date: string; max?: string; name?: string; step?: number }) {
  const to = (days: number) => `${path}?${name}=${addDays(date, days)}`;
  const style = buttonVariants({ variant: "outline" });
  return (
    <form className="mb-4 flex flex-wrap items-center gap-2">
      <Link href={to(-step)} className={style}><CaretLeftIcon aria-hidden />Previous</Link>
      <Input key={date} type="date" name={name} aria-label="Date" defaultValue={date} max={max} required className="w-auto" />
      <Button type="submit" variant="outline">Show</Button>
      {(!max || date < max) && <Link href={to(step)} className={style}>Next<CaretRightIcon aria-hidden /></Link>}
    </form>
  );
}
