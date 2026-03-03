import Link from "next/link";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input, Select } from "@/components/ui/input";

export type ListQuery = { search?: string; left?: string; page?: string };

/** Search and "show people who left", kept in the address so it can be shared and reloaded. */
export function ListFilter({ query, placeholder, children }: { query: ListQuery; placeholder: string; children?: React.ReactNode }) {
  return (
    <form role="search" className="mb-4 flex flex-wrap gap-2">
      <Input name="search" type="search" aria-label="Search" defaultValue={query.search} placeholder={placeholder} maxLength={100} className="max-w-xs" />
      {children}
      <Select name="left" aria-label="Show" defaultValue={query.left ?? ""} className="w-auto">
        <option value="">At the school now</option>
        <option value="true">Left the school</option>
      </Select>
      <Button type="submit" variant="outline">Search</Button>
    </form>
  );
}

export function Pager({ path, query, total }: { path: string; query: Record<string, string | undefined>; total: number }) {
  const page = Number(query.page) || 1, last = Math.ceil(total / 50);
  if (last < 2) return null;
  const to = (n: number) => path + "?" + new URLSearchParams({ ...Object.fromEntries(Object.entries(query).filter(([, v]) => v)) as Record<string, string>, page: String(n) });
  const style = buttonVariants({ variant: "outline" });
  return (
    <nav aria-label="Pages" className="mt-6 flex items-center gap-4">
      {page > 1 && <Link className={style} href={to(page - 1)}>Previous</Link>}
      <span className="text-ink-soft">Page {page} of {last}</span>
      {page < last && <Link className={style} href={to(page + 1)}>Next</Link>}
    </nav>
  );
}

/** Turns page filters into an API query, dropping empty ones. */
export function toQuery(values: Record<string, string | undefined>) {
  return "?" + new URLSearchParams(Object.entries(values).filter((e): e is [string, string] => Boolean(e[1])));
}

export function Details({ items }: { items: [string, React.ReactNode][] }) {
  return (
    <dl className="grid max-w-3xl grid-cols-[minmax(7rem,11rem)_minmax(0,1fr)] rounded-lg border bg-paper">
      {items.map(([name, value]) => (
        <div key={name} className="col-span-full grid grid-cols-subgrid border-b border-rule px-5 py-3 last:border-0">
          <dt className="text-ink-soft">{name}</dt>
          <dd className="font-medium">{value || "Not recorded"}</dd>
        </div>
      ))}
    </dl>
  );
}
