"use client";

import Link from "next/link";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { IncidentStatus, SeverityBadge } from "@/components/IncidentBadge";
import { api } from "@/lib/api";
import { formatDateTime, formatDuration } from "@/lib/format";
import type { Incident } from "@/types";

const TABS = [
  { key: "active", label: "Active" },
  { key: "resolved", label: "Resolved" },
  { key: "all", label: "All" },
] as const;

export default function IncidentsPage() {
  const [tab, setTab] = useState<(typeof TABS)[number]["key"]>("active");
  const { data, isLoading, error } = useQuery({
    queryKey: ["incidents", tab],
    queryFn: () => api<{ incidents: Incident[]; active_count: number }>(`/incidents?status=${tab}`),
    refetchInterval: 10_000,
  });
  const incidents = data?.incidents ?? [];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-white">Incidents</h1>
        <p className="mt-1 text-sm text-muted">
          Incidents open automatically when a monitor goes down or stays slow, and resolve when it recovers.
        </p>
      </div>

      <div className="flex gap-2" role="group" aria-label="Filter incidents">
        {TABS.map((t) => (
          <button key={t.key} onClick={() => setTab(t.key)} aria-pressed={tab === t.key}
            className={tab === t.key ? "btn bg-accent text-white" : "btn-ghost"}>
            {t.label}{t.key === "active" && data ? ` (${data.active_count})` : ""}
          </button>
        ))}
      </div>

      {error && <p className="text-sm text-bad">Could not load incidents. Refresh to try again.</p>}
      {isLoading && <p className="text-sm text-muted">Loading incidents…</p>}

      {!isLoading && incidents.length === 0 && (
        <div className="rounded-2xl border border-dashed border-line p-8 text-center text-slate-300">
          {tab === "active" ? "No active incidents. Everything is running smoothly." : "No incidents to show."}
        </div>
      )}

      {incidents.length > 0 && (
        <div className="overflow-x-auto rounded-2xl border border-line bg-card">
          <table className="w-full min-w-[720px] text-left text-sm">
            <thead className="border-b border-line text-muted">
              <tr>
                <th className="px-4 py-3 font-medium">Incident</th>
                <th className="px-4 py-3 font-medium">Severity</th>
                <th className="px-4 py-3 font-medium">Status</th>
                <th className="px-4 py-3 font-medium">Started</th>
                <th className="px-4 py-3 font-medium">Duration</th>
              </tr>
            </thead>
            <tbody>
              {incidents.map((i) => (
                <tr key={i.id} className="border-b border-line last:border-0">
                  <td className="px-4 py-3">
                    <Link href={`/incidents/${i.id}`} className="font-medium text-white hover:text-accent">{i.title}</Link>
                    <p className="max-w-xs truncate text-muted" title={i.description}>{i.description}</p>
                  </td>
                  <td className="px-4 py-3"><SeverityBadge severity={i.severity} /></td>
                  <td className="px-4 py-3"><IncidentStatus status={i.status} /></td>
                  <td className="px-4 py-3 text-muted">{formatDateTime(i.started_at)}</td>
                  <td className="px-4 py-3 text-muted">{formatDuration(i.duration_seconds)}{i.status === "active" ? " (ongoing)" : ""}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
