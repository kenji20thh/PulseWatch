"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { ChartCard } from "@/components/charts";
import { api } from "@/lib/api";
import { formatDuration, timeAgo } from "@/lib/format";
import type { Server, ServerMetric } from "@/types";

const time = (iso: string) => new Date(iso).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
const percent = (used: number, total: number) => (total ? Math.round((used / total) * 1000) / 10 : 0);

function Graph({ title, data, unit, max }: {
  title: string; data: { at: string; value: number }[]; unit: string; max?: number;
}) {
  return (
    <ChartCard title={title} subtitle="Last hour" empty={data.length === 0}>
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data}>
          <CartesianGrid stroke="#232937" vertical={false} />
          <XAxis dataKey="at" tickFormatter={time} minTickGap={32} stroke="#8B93A7" fontSize={11} />
          <YAxis width={64} domain={[0, max ?? "auto"]} unit={unit} stroke="#8B93A7" fontSize={11} />
          <Tooltip contentStyle={{ background: "#141820", border: "1px solid #232937" }} />
          <Area dataKey="value" name={title} unit={unit} stroke="#6366F1" fill="#6366F1" fillOpacity={0.2} />
        </AreaChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}

export default function ServerPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const queryClient = useQueryClient();
  const [confirming, setConfirming] = useState(false);
  const [failed, setFailed] = useState(false);
  const { data, error } = useQuery({
    queryKey: ["server", id],
    queryFn: () => api<{ server: Server; metrics: ServerMetric[] }>(`/servers/${id}`),
    refetchInterval: 15_000,
  });

  async function remove() {
    try {
      await api(`/servers/${id}`, { method: "DELETE" });
      await queryClient.invalidateQueries({ queryKey: ["servers"] });
      router.push("/servers");
    } catch {
      setFailed(true);
    }
  }

  if (!data) {
    return <p className="text-sm text-muted">{error ? "Could not load this server." : "Loading…"}</p>;
  }
  const { server, metrics } = data;
  const last = metrics[metrics.length - 1];
  const series = (value: (m: ServerMetric) => number) => metrics.map((m) => ({ at: m.at, value: value(m) }));

  return (
    <div className="space-y-6">
      <Link href="/servers" className="text-sm text-muted hover:text-white">← Servers</Link>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-white">{server.name}</h1>
          <p className="text-sm text-muted">
            <span className={server.online ? "text-ok" : "text-bad"}>{server.online ? "Online" : "Offline"}</span>
            {" · "}last seen {timeAgo(server.last_seen_at)}
            {last && ` · uptime ${formatDuration(last.uptime_seconds)}`}
          </p>
        </div>
        <button className="btn-ghost" onClick={() => (confirming ? remove() : setConfirming(true))}>
          {confirming ? "Click again to delete" : "Delete"}
        </button>
      </div>
      {failed && <p className="text-sm text-bad">Could not delete the server. Try again.</p>}
      <div className="grid gap-4 lg:grid-cols-2">
        <Graph title="CPU" unit="%" max={100} data={series((m) => Math.round(m.cpu_percent * 10) / 10)} />
        <Graph title="Memory" unit="%" max={100} data={series((m) => percent(m.mem_used, m.mem_total))} />
        <Graph title="Disk" unit="%" max={100} data={series((m) => percent(m.disk_used, m.disk_total))} />
        <Graph title="Network in" unit=" KB/s" data={series((m) => Math.round(m.net_rx_bps / 1024))} />
        <Graph title="Network out" unit=" KB/s" data={series((m) => Math.round(m.net_tx_bps / 1024))} />
      </div>
    </div>
  );
}
