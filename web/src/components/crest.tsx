import { cn } from "@/lib/utils";
import { initials, logoUrl, lookOf } from "@/lib/look";

const shield = "M4 5.5C4 4.1 5.1 3 6.5 3h27C34.9 3 36 4.1 36 5.5V21c0 8.2-6.2 13.4-16 17C10.2 34.4 4 29.2 4 21V5.5Z";

/** A school's logo, or its initials on a shield in its colour until it has one. */
export function Crest({ name, colours, logo, className = "size-10" }: { name: string; colours: string; logo?: string; className?: string }) {
  if (logo) {
    // The picture is ours, already small, and cached for good.
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={logo.startsWith("data:") ? logo : logoUrl(logo)} alt="" className={cn("shrink-0 rounded-sm bg-white object-contain p-0.5", className)} />;
  }
  return (
    <svg aria-hidden viewBox="0 0 40 40" {...lookOf({ colours })} className={cn("shrink-0", className)}>
      <path d={shield} fill="var(--school)" stroke="#fff" strokeOpacity=".55" strokeWidth="1.2" />
      <text x="20" y="20" textAnchor="middle" dominantBaseline="central" fill="#fff" fontSize="13.5" fontWeight="650" letterSpacing="-.2">{initials(name)}</text>
    </svg>
  );
}

/** The outline of a shield, for decoration. */
export function Shield(props: React.SVGProps<SVGSVGElement>) {
  return <svg aria-hidden viewBox="0 0 40 40" fill="none" {...props}><path d={shield} vectorEffect="non-scaling-stroke" /></svg>;
}

/** A person's initials. */
export function Avatar({ name, className = "size-8 text-xs" }: { name: string; className?: string }) {
  return <span aria-hidden className={cn("grid shrink-0 place-items-center rounded-full bg-school-wash font-semibold text-school", className)}>{initials(name)}</span>;
}
