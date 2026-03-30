import type { Metadata } from "next";
import Link from "next/link";
import { Pager, toQuery } from "@/components/people-list";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input, Select } from "@/components/ui/input";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { getSchool, read } from "@/lib/server";
import { LibraryTabs } from "./tabs";

export const metadata: Metadata = { title: "Library" };

export default async function Page({ searchParams }: PageProps<"/library">) {
  const { can } = await getSchool();
  const { search, category, page } = (await searchParams) as Record<string, string | undefined>;
  const query = { search, category, page };
  const { total, books, categories } = await read<Schemas["BookPage"]>("/books" + toQuery(query));
  const filtered = Boolean(search || category);
  return (
    <>
      <PageHeader title="Library" actions={can("library:manage") && <Link href="/library/new" className={buttonVariants()}>Add a book</Link>}>
        {total > 0 && `${total.toLocaleString("en-IN")} ${total === 1 ? "title" : "titles"}${search ? ` matching “${search}”` : ""}${category ? ` in ${category}` : ""}.`}
      </PageHeader>
      <LibraryTabs current="/library" can={can} />
      <form role="search" className="mb-4 flex flex-wrap gap-2">
        <Input name="search" type="search" aria-label="Search" defaultValue={search} placeholder="Title, author or number" maxLength={100} className="max-w-xs" />
        <Select name="category" aria-label="Category" defaultValue={category ?? ""} className="w-auto">
          <option value="">Every category</option>
          {categories.map((c) => <option key={c}>{c}</option>)}
        </Select>
        <Button type="submit" variant="outline">Search</Button>
      </form>
      {total === 0 ? (
        <Empty title={filtered ? "No books match" : "No books yet"}>{filtered ? "Try another title, author or category." : can("library:manage") ? "Add the first book with its copies, then lend it from the desk." : "Books appear here once the school adds them."}</Empty>
      ) : (
        <Table label="Books">
          <TableHeader><tr><TableHead>Book</TableHead><TableHead className="max-md:hidden">Category</TableHead><TableHead>Shelf</TableHead><TableHead>On the shelf now</TableHead></tr></TableHeader>
          <TableBody>
            {books.map((b) => (
              <TableRow key={b.id}>
                <TableCell><Link href={`/library/${b.id}`} className="link">{b.title}</Link>{b.author && <span className="block text-ink-soft">{b.author}</span>}</TableCell>
                <TableCell className="max-md:hidden">{b.category}</TableCell>
                <TableCell>{b.shelf}</TableCell>
                <TableCell>{b.available > 0 ? <><span className="font-semibold">{b.available}</span> <span className="text-ink-soft">of {b.copies}</span></> : <Tag tone={b.copies ? "warn" : "note"}>{b.copies ? "All lent" : "No copies"}</Tag>}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      <Pager path="/library" query={query} total={total} />
    </>
  );
}
