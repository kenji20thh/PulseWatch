export const RANGES = ["24h", "7d", "30d", "90d"] as const;
export type Range = (typeof RANGES)[number];

export default function RangeSelector({ value, onChange }: { value: Range; onChange: (r: Range) => void }) {
  return (
    <div className="flex gap-2" role="group" aria-label="Time range">
      {RANGES.map((r) => (
        <button key={r} onClick={() => onChange(r)} aria-pressed={value === r}
          className={value === r ? "btn bg-accent text-white" : "btn-ghost"}>
          {r}
        </button>
      ))}
    </div>
  );
}
