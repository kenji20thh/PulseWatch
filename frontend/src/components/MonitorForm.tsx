"use client";

import { useState, type FormEvent } from "react";
import type { Monitor, MonitorInput } from "@/types";

function headersToText(json: string): string {
  try {
    const o = JSON.parse(json) as Record<string, string>;
    return Object.entries(o).map(([k, v]) => `${k}: ${v}`).join("\n");
  } catch {
    return "";
  }
}

function parseHeaders(text: string): Record<string, string> | string {
  const out: Record<string, string> = {};
  for (const raw of text.split("\n")) {
    const line = raw.trim();
    if (!line) continue;
    const i = line.indexOf(":");
    if (i <= 0) return `Invalid header line “${line}”. Use the format Name: value`;
    out[line.slice(0, i).trim()] = line.slice(i + 1).trim();
  }
  return out;
}

export default function MonitorForm({ monitor, onSubmit, onCancel, busy, error }: {
  monitor?: Monitor;
  onSubmit: (v: MonitorInput) => void;
  onCancel: () => void;
  busy: boolean;
  error: string;
}) {
  const [v, setV] = useState({
    name: monitor?.name ?? "",
    url: monitor?.url ?? "https://",
    method: monitor?.method ?? "GET",
    interval_seconds: monitor?.interval_seconds ?? 300,
    group: monitor?.group ?? "",
    expected_status: monitor?.expected_status ?? "200-299",
    timeout_seconds: monitor?.timeout_seconds ?? 10,
    failure_threshold: monitor?.failure_threshold ?? 3,
    slow_threshold_ms: monitor?.slow_threshold_ms ?? 2000,
    keyword: monitor?.keyword ?? "",
    headers: monitor ? headersToText(monitor.headers) : "",
    body: monitor?.body ?? "",
  });
  const [localError, setLocalError] = useState("");
  const set = <K extends keyof typeof v>(k: K, val: (typeof v)[K]) => setV((p) => ({ ...p, [k]: val }));
  const canHaveBody = !["GET", "HEAD"].includes(v.method);

  function submit(e: FormEvent) {
    e.preventDefault();
    const headers = parseHeaders(v.headers);
    if (typeof headers === "string") return setLocalError(headers);
    setLocalError("");
    onSubmit({
      name: v.name.trim(), url: v.url.trim(), method: v.method, headers,
      body: canHaveBody ? v.body : "", expected_status: v.expected_status.trim(),
      timeout_seconds: v.timeout_seconds, interval_seconds: v.interval_seconds,
      failure_threshold: v.failure_threshold, slow_threshold_ms: v.slow_threshold_ms,
      keyword: v.keyword.trim(), group: v.group.trim(),
    });
  }

  const num = (k: "timeout_seconds" | "failure_threshold" | "slow_threshold_ms") =>
    (e: React.ChangeEvent<HTMLInputElement>) => set(k, Number(e.target.value));

  return (
    <form onSubmit={submit} className="space-y-4 rounded-2xl border border-line bg-card p-5">
      <h2 className="text-lg font-semibold text-white">{monitor ? `Edit “${monitor.name}”` : "Add a monitor"}</h2>

      <div className="grid gap-4 md:grid-cols-2">
        <div>
          <label className="label" htmlFor="m-name">Name</label>
          <input id="m-name" className="input" value={v.name} onChange={(e) => set("name", e.target.value)} required maxLength={100} />
        </div>
        <div>
          <label className="label" htmlFor="m-url">URL</label>
          <input id="m-url" type="url" className="input" value={v.url} onChange={(e) => set("url", e.target.value)} required />
        </div>
        <div>
          <label className="label" htmlFor="m-method">Method</label>
          <select id="m-method" className="input" value={v.method} onChange={(e) => set("method", e.target.value)}>
            {["GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"].map((m) => <option key={m}>{m}</option>)}
          </select>
        </div>
        <div>
          <label className="label" htmlFor="m-interval">Check every</label>
          <select id="m-interval" className="input" value={v.interval_seconds} onChange={(e) => set("interval_seconds", Number(e.target.value))}>
            <option value={60}>1 minute</option>
            <option value={300}>5 minutes</option>
            <option value={600}>10 minutes</option>
          </select>
        </div>
        <div>
          <label className="label" htmlFor="m-group">Group (optional)</label>
          <input id="m-group" className="input" value={v.group} onChange={(e) => set("group", e.target.value)} maxLength={100} />
        </div>
      </div>

      <details className="rounded-md border border-line p-3" open={!!monitor}>
        <summary className="cursor-pointer text-sm text-slate-300">Advanced options</summary>
        <div className="mt-4 grid gap-4 md:grid-cols-2">
          <div>
            <label className="label" htmlFor="m-status">Expected status codes</label>
            <input id="m-status" className="input" value={v.expected_status} onChange={(e) => set("expected_status", e.target.value)} placeholder="200-299 or 200,204" />
          </div>
          <div>
            <label className="label" htmlFor="m-keyword">Keyword that must appear in the response</label>
            <input id="m-keyword" className="input" value={v.keyword} onChange={(e) => set("keyword", e.target.value)} maxLength={200} />
          </div>
          <div>
            <label className="label" htmlFor="m-timeout">Timeout (seconds, 1–60)</label>
            <input id="m-timeout" type="number" min={1} max={60} className="input" value={v.timeout_seconds} onChange={num("timeout_seconds")} />
          </div>
          <div>
            <label className="label" htmlFor="m-threshold">Failed checks before “down” (1–10)</label>
            <input id="m-threshold" type="number" min={1} max={10} className="input" value={v.failure_threshold} onChange={num("failure_threshold")} />
          </div>
          <div>
            <label className="label" htmlFor="m-slow">Slow response threshold (ms)</label>
            <input id="m-slow" type="number" min={100} max={60000} className="input" value={v.slow_threshold_ms} onChange={num("slow_threshold_ms")} />
          </div>
          <div className="md:col-span-2">
            <label className="label" htmlFor="m-headers">Custom headers (one per line, Name: value)</label>
            <textarea id="m-headers" className="input min-h-20 font-mono text-xs" value={v.headers} onChange={(e) => set("headers", e.target.value)} placeholder={"Authorization: Bearer …\nX-Api-Key: …"} />
          </div>
          {canHaveBody && (
            <div className="md:col-span-2">
              <label className="label" htmlFor="m-body">Request body</label>
              <textarea id="m-body" className="input min-h-20 font-mono text-xs" value={v.body} onChange={(e) => set("body", e.target.value)} maxLength={10000} />
            </div>
          )}
        </div>
      </details>

      {(localError || error) && <p role="alert" className="text-sm text-bad">{localError || error}</p>}
      <div className="flex gap-2">
        <button className="btn-primary" disabled={busy}>{busy ? "Saving…" : monitor ? "Save changes" : "Save monitor"}</button>
        <button type="button" className="btn-ghost" onClick={onCancel}>Cancel</button>
      </div>
    </form>
  );
}
