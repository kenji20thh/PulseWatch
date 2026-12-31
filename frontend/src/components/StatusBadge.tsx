import type { MonitorStatus } from "@/types";

const styles: Record<MonitorStatus, { dot: string; text: string; label: string }> = {
  up: { dot: "bg-ok", text: "text-ok", label: "Operational" },
  degraded: { dot: "bg-warn", text: "text-warn", label: "Degraded" },
  down: { dot: "bg-bad", text: "text-bad", label: "Down" },
  paused: { dot: "bg-muted", text: "text-muted", label: "Paused" },
  pending: { dot: "bg-muted", text: "text-muted", label: "Waiting for first check" },
};

export default function StatusBadge({ status }: { status: MonitorStatus }) {
  const s = styles[status];
  return (
    <span className={`inline-flex items-center gap-1.5 whitespace-nowrap rounded-full bg-white/5 px-2.5 py-1 text-xs font-medium ${s.text}`}>
      <span className={`h-2 w-2 rounded-full ${s.dot}`} aria-hidden /> {s.label}
    </span>
  );
}
