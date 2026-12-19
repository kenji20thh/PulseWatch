"use client";

import { Area, AreaChart, Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import type { ReactNode } from "react";
import type { Range } from "./RangeSelector";

const C = { accent: "#6366F1", ok: "#22C55E", bad: "#EF4444", grid: "#232937", text: "#8B93A7" };
const tooltipStyle = { background: "#141820", border: "1px solid #232937", borderRadius: 8, fontSize: 12 };
const axis = { stroke: C.text, fontSize: 11, tickLine: false, axisLine: false } as const;
const margin = { top: 5, right: 8, left: 0, bottom: 0 };

function tickFormatter(range: Range) {
  return (iso: string) => {
    const d = new Date(iso);
    return range === "24h"
      ? d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
      : d.toLocaleDateString([], { month: "short", day: "numeric" });
  };
}
const labelFormatter = (iso: string) => new Date(iso).toLocaleString([], { dateStyle: "medium", timeStyle: "short" });

export function ChartCard({ title, subtitle, empty, children }: {
  title: string; subtitle?: string; empty: boolean; children: ReactNode;
}) {
  return (
    <section className="rounded-xl border border-line bg-card p-4">
      <h3 className="text-sm font-medium text-white">{title}</h3>
      {subtitle && <p className="text-xs text-muted">{subtitle}</p>}
      <div className="mt-3 h-56">
        {empty ? (
          <div className="flex h-full items-center justify-center text-sm text-muted">No checks in this period yet.</div>
        ) : (
          children
        )}
      </div>
    </section>
  );
}

export function ResponseTimeChart({ data, range }: { data: { time: string; avg_response_ms: number }[]; range: Range }) {
  return (
    <ChartCard title="Response time" subtitle="Average of successful checks" empty={data.length === 0}>
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data} margin={margin}>
          <defs>
            <linearGradient id="gResp" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor={C.accent} stopOpacity={0.35} />
              <stop offset="100%" stopColor={C.accent} stopOpacity={0} />
            </linearGradient>
          </defs>
          <CartesianGrid stroke={C.grid} vertical={false} />
          <XAxis dataKey="time" tickFormatter={tickFormatter(range)} minTickGap={32} {...axis} />
          <YAxis width={52} unit=" ms" {...axis} />
          <Tooltip contentStyle={tooltipStyle} labelFormatter={labelFormatter} formatter={(v) => `${v} ms`} />
          <Area type="monotone" dataKey="avg_response_ms" name="Avg response" stroke={C.accent} strokeWidth={2} fill="url(#gResp)" />
        </AreaChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}

export function UptimeChart({ data, range }: { data: { time: string; uptime_percent: number }[]; range: Range }) {
  return (
    <ChartCard title="Uptime" subtitle="Share of successful checks" empty={data.length === 0}>
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data} margin={margin}>
          <defs>
            <linearGradient id="gUp" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor={C.ok} stopOpacity={0.3} />
              <stop offset="100%" stopColor={C.ok} stopOpacity={0} />
            </linearGradient>
          </defs>
          <CartesianGrid stroke={C.grid} vertical={false} />
          <XAxis dataKey="time" tickFormatter={tickFormatter(range)} minTickGap={32} {...axis} />
          <YAxis width={44} domain={[0, 100]} unit="%" {...axis} />
          <Tooltip contentStyle={tooltipStyle} labelFormatter={labelFormatter} formatter={(v) => `${v}%`} />
          <Area type="monotone" dataKey="uptime_percent" name="Uptime" stroke={C.ok} strokeWidth={2} fill="url(#gUp)" />
        </AreaChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}

export function ChecksChart({ data, range }: { data: { time: string; ok: number; failed: number }[]; range: Range }) {
  return (
    <ChartCard title="Successful vs failed checks" subtitle="Green: successful · Red: failed" empty={data.length === 0}>
      <ResponsiveContainer width="100%" height="100%">
        <BarChart data={data} margin={margin}>
          <CartesianGrid stroke={C.grid} vertical={false} />
          <XAxis dataKey="time" tickFormatter={tickFormatter(range)} minTickGap={32} {...axis} />
          <YAxis width={44} allowDecimals={false} {...axis} />
          <Tooltip contentStyle={tooltipStyle} labelFormatter={labelFormatter} cursor={{ fill: "rgba(255,255,255,0.04)" }} />
          <Bar dataKey="ok" name="Successful" stackId="checks" fill={C.ok} />
          <Bar dataKey="failed" name="Failed" stackId="checks" fill={C.bad} />
        </BarChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}

export function DowntimeChart({ data, range, subtitle }: {
  data: { time: string; minutes: number }[]; range: Range; subtitle?: string;
}) {
  return (
    <ChartCard title="Downtime" subtitle={subtitle ?? "Estimated from failed checks"} empty={data.length === 0}>
      <ResponsiveContainer width="100%" height="100%">
        <BarChart data={data} margin={margin}>
          <CartesianGrid stroke={C.grid} vertical={false} />
          <XAxis dataKey="time" tickFormatter={tickFormatter(range)} minTickGap={32} {...axis} />
          <YAxis width={52} unit=" min" {...axis} />
          <Tooltip contentStyle={tooltipStyle} labelFormatter={labelFormatter} formatter={(v) => `${v} min`} cursor={{ fill: "rgba(255,255,255,0.04)" }} />
          <Bar dataKey="minutes" name="Downtime" fill={C.bad} />
        </BarChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}
