"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { Monitor } from "@/types";

export default function OverviewPage() {
  const { data, isLoading, error } = useQuery({
    queryKey: ["monitors"],
    queryFn: () => api<{ monitors: Monitor[] }>("/monitors"),
    refetchInterval: 15_000,
  });
  const monitors = data?.monitors ?? [];
  const count = (s: string) => monitors.filter((m) => m.status === s).length;

  const stats = [
    { label: "Monitors", value: monitors.length, color: "text-white" },
    { label: "Operational", value: count("up"), color: "text-ok" },
    { label: "Degraded", value: count("degraded"), color: "text-warn" },
    { label: "Down", value: count("down"), color: "text-bad" },
  ];

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold text-white">Overview</h1>
      {error && <p className="text-sm text-bad">Could not load your monitors. Refresh to try again.</p>}
      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        {stats.map((s) => (
          <div key={s.label} className="rounded-xl border border-line bg-card p-4">
            <p className="text-sm text-muted">{s.label}</p>
            <p className={`mt-1 text-3xl font-semibold ${s.color}`}>{isLoading ? "–" : s.value}</p>
          </div>
        ))}
      </div>
      {!isLoading && monitors.length === 0 && (
        <div className="rounded-xl border border-dashed border-line p-8 text-center">
          <p className="text-slate-300">You aren’t monitoring anything yet.</p>
          <Link href="/monitors" className="btn-primary mt-4">Add your first monitor</Link>
        </div>
      )}
      <p className="text-sm text-muted">Uptime, response time charts and incidents arrive with the monitoring engine.</p>
    </div>
  );
}
