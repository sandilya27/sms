import type { Metadata } from "next";
import { PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { getSchool, read } from "@/lib/server";
import { BrandingForm } from "./form";

export const metadata: Metadata = { title: "Branding" };

export default async function Page() {
  const { school } = await getSchool();
  const { code } = await read<Schemas["Settings"]>("/school");
  return (
    <>
      <PageHeader title="Branding">Your logo, colour and style. Everyone in your school sees them as soon as you save.</PageHeader>
      <BrandingForm school={school} code={code} />
    </>
  );
}
