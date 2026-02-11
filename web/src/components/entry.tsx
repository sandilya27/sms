import { Assembly } from "@/components/ui/colours";

/** The frame for pages outside a school: login, password reset, choosing a school. */
export function Entry({ title, intro, children }: { title: string; intro?: string; children: React.ReactNode }) {
  return (
    <main className="grid min-h-dvh grid-rows-[5rem_1fr] lg:grid-cols-[minmax(0,5fr)_minmax(0,6fr)] lg:grid-rows-1">
      <Assembly className="lg:order-2" />
      <div className="flex flex-col px-6 py-12 lg:justify-center sm:px-12 lg:px-20">
        <div className="w-full max-w-sm">
          <h1 className="text-3xl font-bold tracking-[-0.025em]">{title}</h1>
          {intro && <p className="mt-3 text-base text-ink-soft">{intro}</p>}
          <div className="mt-8">{children}</div>
        </div>
      </div>
    </main>
  );
}
