import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Entry } from "@/components/entry";
import { Notice } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { rupees } from "@/lib/format";
import { read } from "@/lib/server";
import { Outcomes } from "./outcomes";

export const metadata: Metadata = { title: "Practice payment", robots: { index: false } };

/** Stands in for a payment gateway's own page. The API has no such route in production. */
export default async function Page({ searchParams }: PageProps<"/mock-checkout">) {
  const token = (await searchParams).token;
  if (typeof token !== "string") notFound();
  const c = await read<Schemas["Checkout"]>(`/mock-checkout?token=${encodeURIComponent(token)}`);
  return (
    <Entry title={`Pay ${rupees(c.amount)}`} intro={c.title}>
      <Notice tone="warn" className="mb-6">This is a practice page. No real money moves, and no card details are needed.</Notice>
      <Outcomes token={token} invoice={c.invoiceId} />
    </Entry>
  );
}
