"use client";

import { Button } from "@/components/ui/button";
import { PageHeader } from "@/components/ui/page";

export default function ErrorPage({ reset }: { reset: () => void }) {
  return (
    <div className="p-8">
      <PageHeader title="This page could not be loaded">
        The server may be busy, or you may not have access to this page. Try again, and tell your school&apos;s admin if it keeps happening.
      </PageHeader>
      <Button onClick={reset}>Try again</Button>
    </div>
  );
}
