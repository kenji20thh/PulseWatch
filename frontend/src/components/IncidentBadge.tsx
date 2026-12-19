import type { Incident } from "@/types";

export function SeverityBadge({ severity }: { severity: Incident["severity"] }) {
  const outage = severity === "critical";
  return (
    <span className={`inline-flex shrink-0 items-center rounded-full border px-2 py-0.5 text-xs font-medium ${
      outage ? "border-bad/40 bg-bad/10 text-bad" : "border-warn/40 bg-warn/10 text-warn"}`}>
      {outage ? "Outage" : "Degraded performance"}
    </span>
  );
}

export function IncidentStatus({ status }: { status: Incident["status"] }) {
  const active = status === "active";
  return (
    <span className={`inline-flex shrink-0 items-center gap-1.5 text-sm ${active ? "text-bad" : "text-ok"}`}>
      <span className={`h-2 w-2 rounded-full ${active ? "bg-bad" : "bg-ok"}`} aria-hidden />
      {active ? "Active" : "Resolved"}
    </span>
  );
}
