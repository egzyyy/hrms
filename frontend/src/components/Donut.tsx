export interface DonutSegment { label: string; value: number; color: string; }

/** Lightweight SVG ring chart — no external charting dependency. */
export function Donut({ segments, centerLabel }: { segments: DonutSegment[]; centerLabel?: string }) {
  const total = segments.reduce((sum, s) => sum + s.value, 0);
  const size = 180;
  const stroke = 22;
  const r = (size - stroke) / 2;
  const c = 2 * Math.PI * r;

  let offset = 0;
  const arcs = segments.map((s) => {
    const frac = total > 0 ? s.value / total : 0;
    const len = frac * c;
    const arc = { ...s, dasharray: `${len} ${c - len}`, dashoffset: -offset };
    offset += len;
    return arc;
  });

  return (
    <div className="flex flex-col items-center gap-4 sm:flex-row sm:items-center sm:gap-6">
      <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} className="shrink-0">
        <g transform={`rotate(-90 ${size / 2} ${size / 2})`}>
          <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke="#E2E8F0" strokeWidth={stroke} />
          {arcs.map((a) => (
            <circle
              key={a.label}
              cx={size / 2}
              cy={size / 2}
              r={r}
              fill="none"
              stroke={a.color}
              strokeWidth={stroke}
              strokeDasharray={a.dasharray}
              strokeDashoffset={a.dashoffset}
            />
          ))}
        </g>
        <text x="50%" y="47%" textAnchor="middle" className="fill-text-primary" fontSize="28" fontWeight="700">{total}</text>
        <text x="50%" y="60%" textAnchor="middle" className="fill-text-secondary" fontSize="12">{centerLabel ?? "Total"}</text>
      </svg>
      <ul className="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-1">
        {segments.map((s) => (
          <li key={s.label} className="flex items-center gap-2 text-sm">
            <span className="h-2.5 w-2.5 rounded-full" style={{ backgroundColor: s.color }} />
            <span className="text-text-secondary">{s.label}</span>
            <span className="ml-auto font-medium">{s.value}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
