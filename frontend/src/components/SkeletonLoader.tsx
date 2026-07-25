export function SkeletonLoader({ rows = 5 }: { rows?: number }) {
  return (
    <div className="space-y-2">
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="h-12 rounded-control bg-border/60 animate-pulse" />
      ))}
    </div>
  );
}
