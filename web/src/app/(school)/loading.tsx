export default function Loading() {
  return (
    <div role="status" className="grid animate-pulse gap-4">
      <span className="sr-only">Loading</span>
      <div className="mb-2 h-8 w-64 rounded-md bg-rule" />
      <div className="overflow-hidden rounded-lg border bg-paper">
        <div className="h-10 bg-wash" />
        {[...Array(7)].map((_, i) => <div key={i} className="flex h-14 items-center gap-3 border-t px-5"><span className="size-8 rounded-full bg-wash" /><span className="h-3 w-44 rounded-full bg-wash" /><span className="ml-auto h-3 w-20 rounded-full bg-wash" /></div>)}
      </div>
    </div>
  );
}
