import Link from "next/link";
import { Crest, Shield } from "@/components/crest";
import { type Look, lookOf, schoolColours } from "@/lib/look";
import { cn } from "@/lib/utils";

/**
 * The frame for pages outside a school: login, password reset, choosing a school.
 * Given a school, it wears that school's look instead of ours.
 */
export function Entry({ title, intro, school, children }: { title: string; intro?: string; school?: Look & { name: string }; children: React.ReactNode }) {
  return (
    <main {...lookOf({ ...(school ?? { colours: "slate" }) })} className="grid min-h-dvh grid-rows-[auto_1fr] bg-paper text-ink lg:grid-cols-[minmax(0,11fr)_minmax(0,10fr)] lg:grid-rows-1">
      <div className="relative isolate flex items-center gap-4 overflow-hidden bg-school-deep px-6 py-5 text-white sm:px-12 lg:order-2 lg:flex-col lg:justify-center lg:gap-7 lg:p-12 lg:text-center">
        {school ? (
          <>
            <Shield className="absolute top-1/2 left-1/2 -z-10 hidden size-[46rem] -translate-1/2 stroke-white/12 lg:block" />
            <Shield className="absolute top-1/2 left-1/2 -z-10 hidden size-[34rem] -translate-1/2 stroke-white/18 lg:block" />
            <Crest name={school.name} colours={school.colours} logo={school.logo} className="size-12 lg:size-36" />
            <div>
              <p className="text-lg leading-tight font-semibold text-balance lg:text-3xl lg:tracking-[-0.025em]">{school.name}</p>
              {school.motto && <p className="mt-0.5 text-school-light lg:mt-3 lg:text-lg">{school.motto}</p>}
            </div>
          </>
        ) : (
          <>
            <Crests className="hidden lg:grid" />
            <div className="lg:absolute lg:inset-x-12 lg:bottom-12 lg:text-left">
              <p className="on-dark text-lg font-semibold lg:text-2xl lg:tracking-[-0.022em]"><Link href="/">School ERP</Link></p>
              <p className="hidden max-w-[34ch] text-base text-school-light lg:mt-1 lg:block">Attendance, timetables, leave and records, under your own school&apos;s name and colours.</p>
            </div>
          </>
        )}
      </div>
      <div className="flex flex-col px-6 py-10 sm:px-12 lg:justify-center lg:px-20">
        <div className="mx-auto w-full max-w-md lg:mx-0">
          <h1 className="text-3xl font-semibold tracking-[-0.03em]">{title}</h1>
          {intro && <p className="mt-2 text-base text-ink-soft">{intro}</p>}
          <div className="mt-8">{children}</div>
        </div>
      </div>
    </main>
  );
}

/** Many schools, each in its own colour. */
function Crests({ className }: { className?: string }) {
  return (
    <div aria-hidden className={cn("absolute -top-10 -right-16 -left-10 -z-10 grid-cols-5 gap-6 [mask-image:linear-gradient(#000_45%,transparent_82%)]", className)}>
      {Array.from({ length: 30 }, (_, i) => (
        <svg key={i} viewBox="0 0 40 40" data-colours={schoolColours[(i * 3 + Math.floor(i / 5)) % 8]} className={Math.floor(i / 5) % 2 ? "translate-x-1/2" : ""}>
          <path d="M4 5.5C4 4.1 5.1 3 6.5 3h27C34.9 3 36 4.1 36 5.5V21c0 8.2-6.2 13.4-16 17C10.2 34.4 4 29.2 4 21V5.5Z" fill="var(--school)" stroke="var(--school-light)" strokeOpacity=".5" strokeWidth=".5" />
        </svg>
      ))}
    </div>
  );
}
