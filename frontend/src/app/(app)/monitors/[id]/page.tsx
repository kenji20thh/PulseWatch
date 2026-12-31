"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ChecksChart, DowntimeChart, ResponseTimeChart, UptimeChart } from "@/components/charts";
import RangeSelector, { type Range } from "@/components/RangeSelector";
import StatCard from "@/components/StatCard";
import StatusBadge from "@/components/StatusBadge";
import { api } from "@/lib/api";
import { formatDateTime, formatDuration, timeAgo } from "@/lib/format";
import type { CheckResult, Monitor, Stats, Timeseries } from "@/types";

export default function MonitorDetailPage() {
  const { id } = useParams<{ id: string }>();
  const [range, setRange] = useState<Range>("24h");

  const monitor = useQuery({
    queryKey: ["monitor", id],
    queryFn: () => api<{ monitor: Monitor }>(`/monitors/${id}`),
    refetchInterval: 10_000,
  });
  const stats = useQuery({
    queryKey: ["stats", id, range],
    queryFn: () => api<Stats>(`/monitors/${id}/stats?range=${range}`),
    refetchInterval: 15_000,
  });
  const series = useQuery({
    queryKey: ["timeseries", id, range],
    queryFn: () => api<Timeseries>(`/monitors/${id}/timeseries?range=${range}`),
    refetchInterval: 15_000,
  });
  const results = useQuery({
    queryKey: ["results", id, range],
    queryFn: () => api<{ results: CheckResult[] }>(`/monitors/${id}/results?range=${range}&limit=50`),
    refetchInterval: 15_000,
  });

  if (monitor.isError) {
    return (
      <div className="space-y-3">
        <p className="text-bad">This monitor doesn’t exist or you don’t have access to it.</p>
        <Link href="/monitors" className="text-accent hover:underline">Back to monitors</Link>
      </div>
    );
  }
  if (!monitor.data) return <p className="text-sm text-muted">Loading…</p>;

  const m = monitor.data.monitor;
  const s = stats.data;
  const hasChecks = !!s && s.total_checks > 0;
  const points = series.data?.points ?? [];

  return (
    <div className="space-y-6">
      <div>
        <Link href="/monitors" className="text-sm text-muted hover:text-white">← Monitors</Link>
        <div className="mt-2 flex flex-wrap items-center gap-3">
          <h1 className="text-2xl font-semibold text-white">{m.name}</h1>
          <StatusBadge status={m.status} />
        </div>
        <p className="mt-1 break-all text-sm text-muted">{m.method} {m.url}</p>
        <p className="mt-1 text-sm text-muted">
          Last checked {m.paused ? "– (paused)" : timeAgo(m.last_checked_at)} · every {m.interval_seconds / 60} min
        </p>
        {m.last_error && m.status !== "up" && (
          <p className="mt-2 rounded-md border border-bad/30 bg-bad/10 px-3 py-2 text-sm text-bad">{m.last_error}</p>
        )}
      </div>

      <RangeSelector value={range} onChange={setRange} />

      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <StatCard label="Uptime" value={s?.uptime_percent != null ? `${s.uptime_percent}%` : "–"} />
        <StatCard label="Avg response" value={hasChecks ? `${s.avg_response_ms} ms` : "–"} />
        <StatCard label="Min / Max" value={hasChecks ? `${s.min_response_ms} / ${s.max_response_ms} ms` : "–"} />
        <StatCard label="Checks" value={s ? s.total_checks : "–"} hint={s ? `${s.failed_checks} failed` : undefined} />
      </div>

      <div className="grid gap-4 lg:grid-cols-2">
        <ResponseTimeChart data={points} range={range} />
        <UptimeChart data={points} range={range} />
        <ChecksChart
          range={range}
          data={points.map((p) => ({ time: p.time, ok: p.total_checks - p.failed_checks, failed: p.failed_checks }))}
        />
        <DowntimeChart
          range={range}
          subtitle={`Estimated total: ${formatDuration(series.data?.estimated_downtime_seconds ?? 0)}`}
          data={points.map((p) => ({ time: p.time, minutes: Math.round(p.downtime_seconds / 6) / 10 }))}
        />
      </div>

      <div>
        <h2 className="mb-3 text-lg font-semibold text-white">Recent checks</h2>
        {results.isLoading && <p className="text-sm text-muted">Loading checks…</p>}
        {results.data && results.data.results.length === 0 && (
          <div className="rounded-2xl border border-dashed border-line p-8 text-center text-slate-300">
            No checks in this period yet. The first one runs within a few seconds of creating the monitor.
          </div>
        )}
        {results.data && results.data.results.length > 0 && (
          <div className="overflow-x-auto rounded-2xl border border-line bg-card">
            <table className="w-full min-w-[640px] text-left text-sm">
              <thead className="border-b border-line text-muted">
                <tr>
                  <th className="px-4 py-3 font-medium">Time</th>
                  <th className="px-4 py-3 font-medium">Result</th>
                  <th className="px-4 py-3 font-medium">Code</th>
                  <th className="px-4 py-3 font-medium">Response</th>
                  <th className="px-4 py-3 font-medium">Details</th>
                </tr>
              </thead>
              <tbody>
                {results.data.results.map((r) => (
                  <tr key={r.id} className="border-b border-line last:border-0">
                    <td className="px-4 py-2.5 text-muted">{formatDateTime(r.checked_at)}</td>
                    <td className={`px-4 py-2.5 ${r.success ? "text-ok" : "text-bad"}`}>{r.success ? "Success" : "Failed"}</td>
                    <td className="px-4 py-2.5 text-muted">{r.status_code || "–"}</td>
                    <td className="px-4 py-2.5 text-muted">{r.response_ms} ms</td>
                    <td className="max-w-xs truncate px-4 py-2.5 text-muted" title={r.error_message}>{r.error_message || "–"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}
