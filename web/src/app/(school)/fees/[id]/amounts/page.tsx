import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { className } from "@/lib/format";
import { read } from "@/lib/server";
import { AmountsForm } from "./form";

export const metadata: Metadata = { title: "Amounts" };

export default async function Page({ params, searchParams }: PageProps<"/fees/[id]/amounts">) {
  const { id } = await params;
  const wanted = (await searchParams).class;
  const [fee, classes] = await Promise.all([read<Schemas["Fee"]>(`/fees/${id}`), read<Schemas["Named"][]>("/classes")]);
  const current = classes.find((c) => c.id === wanted);
  if (!current) notFound();
  return (
    <>
      <PageHeader title={`${fee.name}: ${className(current.name)}`}>What each student pays. <Link href={`/fees/${id}`} className="underline">Back to {fee.name}</Link></PageHeader>
      <AmountsForm key={current.id} fee={fee} current={current} classes={classes} />
    </>
  );
}
