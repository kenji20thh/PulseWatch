"use client";

import Link from "next/link";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ResponseTimeChart, UptimeChart } from "@/components/charts";
import RangeSelector, { type Range } from "@/components/RangeSelector";
import StatCard from "@/components/StatCard";
import Pulse from "@/components/Pulse";
import { api } from "@/lib/api";
import { IncidentStatus, SeverityBadge } from "@/components/IncidentBadge";
import { formatDuration, timeAgo } from "@/lib/format";
import type { Overview } from "@/types";

export default function OverviewPage() {
  const [range, setRange] = useState<Range>("24h");
  const { data, isLoading, error } = useQuery({
    queryKey: ["overview", range],
    queryFn: () => api<Overview>(`/overview?range=${range}`),
    refetchInterval: 10_000, // live updates; push (SSE) can replace this later
  });

  const m = data?.monitors;
  const dash = (v: string | number) => (isLoading ? "–" : v);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-white">Overview</h1>
          <p className="mt-1 flex items-center gap-2 text-xs text-muted">
            <span className="h-1.5 w-1.5 animate-pulse rounded-full bg-ok" aria-hidden /> Live · refreshes every 10 seconds
          </p>
        </div>
        <RangeSelector value={range} onChange={setRange} />
      </div>

      {error && <p className="text-sm text-bad">Could not load the dashboard. Refresh to try again.</p>}

      {m && m.total > 0 && (m.down > 0 || m.degraded > 0 || m.up > 0) && (
        <div role="status" className={`flex items-center justify-between gap-4 rounded-2xl border p-6 ${
          m.down > 0 ? "border-bad/40 bg-bad/10 text-bad" : m.degraded > 0 ? "border-warn/40 bg-warn/10 text-warn" : "border-ok/40 bg-ok/10 text-ok"}`}>
          <p className="text-xl font-semibold">
            {m.down > 0 ? `${m.down} of ${m.total} monitors down` : m.degraded > 0 ? `${m.degraded} of ${m.total} monitors degraded` : m.pending > 0 || m.paused > 0 ? `${m.up} of ${m.total} monitors operational` : "All systems operational"}
          </p>
          <Pulse className="hidden h-10 w-40 sm:block" />
        </div>
      )}

      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <StatCard label="Monitors" value={dash(m?.total ?? 0)} hint={m && m.paused > 0 ? `${m.paused} paused` : undefined} />
        <StatCard label="Operational" value={dash(m?.up ?? 0)} color="text-ok" />
        <StatCard label="Degraded" value={dash(m?.degraded ?? 0)} color="text-warn" />
        <StatCard label="Down" value={dash(m?.down ?? 0)} color="text-bad" />
        <StatCard label="Uptime" value={dash(data?.uptime_percent != null ? `${data.uptime_percent}%` : "–")} hint={`Last ${range}`} />
        <StatCard
          label="Avg response"
          value={dash(data && data.total_checks - data.failed_checks > 0 ? `${data.avg_response_ms} ms` : "–")}
          hint={`Last ${range}`}
        />
        <StatCard
          label="Checks"
          value={dash(data?.total_checks ?? 0)}
          hint={data ? `${data.failed_checks} failed` : undefined}
        />
        <StatCard
          label="Active incidents"
          value={dash(data?.active_incidents ?? 0)}
          color={data && data.active_incidents > 0 ? "text-bad" : "text-white"}
          hint="Currently open"
        />
      </div>

      {!isLoading && m?.total === 0 ? (
        <div className="rounded-2xl border border-dashed border-line p-8 text-center">
          <p className="text-slate-300">You aren’t monitoring anything yet.</p>
          <Link href="/monitors" className="btn-primary mt-4">Add your first monitor</Link>
        </div>
      ) : (
        <>
          <div className="grid gap-4 lg:grid-cols-2">
            <ResponseTimeChart data={data?.series ?? []} range={range} />
            <UptimeChart data={data?.series ?? []} range={range} />
          </div>

          <section>
            <div className="mb-3 flex items-center justify-between">
              <h2 className="text-lg font-semibold text-white">Recent incidents</h2>
              <Link href="/incidents" className="text-sm text-accent hover:underline">View all</Link>
            </div>
            {data && data.recent_incidents.length === 0 && (
              <p className="rounded-2xl border border-dashed border-line p-6 text-center text-sm text-muted">
                No incidents so far. They open automatically when a monitor fails and resolve when it recovers.
              </p>
            )}
            {data && data.recent_incidents.length > 0 && (
              <ul className="divide-y divide-line overflow-hidden rounded-2xl border border-line bg-card">
                {data.recent_incidents.map((i) => (
                  <li key={i.id} className="flex flex-wrap items-center gap-3 px-4 py-2.5 text-sm">
                    <SeverityBadge severity={i.severity} />
                    <Link href={`/incidents/${i.id}`} className="min-w-0 flex-1 truncate font-medium text-white hover:text-accent">
                      {i.title}
                    </Link>
                    <IncidentStatus status={i.status} />
                    <span className="shrink-0 text-xs text-muted">{formatDuration(i.duration_seconds)} · {timeAgo(i.started_at)}</span>
                  </li>
                ))}
              </ul>
            )}
          </section>

          <section>
            <h2 className="mb-3 text-lg font-semibold text-white">Recent activity</h2>
            {data && data.recent.length === 0 && (
              <p className="rounded-2xl border border-dashed border-line p-6 text-center text-sm text-muted">
                No checks have run yet. The first results appear within seconds of adding a monitor.
              </p>
            )}
            {data && data.recent.length > 0 && (
              <ul className="divide-y divide-line overflow-hidden rounded-2xl border border-line bg-card">
                {data.recent.map((a) => (
                  <li key={a.id} className="flex items-center gap-3 px-4 py-2.5 text-sm">
                    <span className={`h-2 w-2 shrink-0 rounded-full ${a.success ? "bg-ok" : "bg-bad"}`} aria-label={a.success ? "Success" : "Failed"} />
                    <Link href={`/monitors/${a.monitor_id}`} className="w-24 shrink-0 sm:w-40 truncate font-medium text-white hover:text-accent">
                      {a.monitor_name}
                    </Link>
                    <span className="min-w-0 flex-1 truncate text-muted">
                      {a.success ? `${a.status_code} · ${a.response_ms} ms` : a.error_message || "Check failed"}
                    </span>
                    <span className="shrink-0 text-xs text-muted">{timeAgo(a.checked_at)}</span>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </div>
  );
}
