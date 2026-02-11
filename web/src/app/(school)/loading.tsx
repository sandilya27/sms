export default function Loading() {
  return (
    <div role="status" className="grid animate-pulse gap-4">
      <span className="sr-only">Loading</span>
      <div className="mb-6 h-9 w-64 rounded-md bg-rule" />
      {[...Array(6)].map((_, i) => <div key={i} className="h-8 bg-wash" />)}
    </div>
  );
}
