"use client";

import { useState, type FormEvent } from "react";
import type { MonitorInput } from "@/types";

export default function MonitorForm({
  onSubmit, onCancel, busy, error,
}: {
  onSubmit: (v: MonitorInput) => void;
  onCancel: () => void;
  busy: boolean;
  error: string;
}) {
  const [v, setV] = useState<MonitorInput>({ name: "", url: "https://", method: "GET", interval_seconds: 300, group: "" });

  function submit(e: FormEvent) {
    e.preventDefault();
    onSubmit({ ...v, group: v.group?.trim() || undefined });
  }

  return (
    <form onSubmit={submit} className="space-y-4 rounded-xl border border-line bg-card p-5">
      <h2 className="text-lg font-semibold text-white">Add a monitor</h2>
      <div className="grid gap-4 md:grid-cols-2">
        <div>
          <label className="label" htmlFor="m-name">Name</label>
          <input id="m-name" className="input" value={v.name} onChange={(e) => setV({ ...v, name: e.target.value })} required />
        </div>
        <div>
          <label className="label" htmlFor="m-url">URL</label>
          <input id="m-url" type="url" className="input" value={v.url} onChange={(e) => setV({ ...v, url: e.target.value })} required />
        </div>
        <div>
          <label className="label" htmlFor="m-method">Method</label>
          <select id="m-method" className="input" value={v.method} onChange={(e) => setV({ ...v, method: e.target.value })}>
            {["GET", "HEAD", "POST", "PUT", "PATCH", "DELETE"].map((m) => <option key={m}>{m}</option>)}
          </select>
        </div>
        <div>
          <label className="label" htmlFor="m-interval">Check every</label>
          <select id="m-interval" className="input" value={v.interval_seconds} onChange={(e) => setV({ ...v, interval_seconds: Number(e.target.value) })}>
            <option value={60}>1 minute</option>
            <option value={300}>5 minutes</option>
            <option value={600}>10 minutes</option>
          </select>
        </div>
        <div>
          <label className="label" htmlFor="m-group">Group (optional)</label>
          <input id="m-group" className="input" value={v.group} onChange={(e) => setV({ ...v, group: e.target.value })} />
        </div>
      </div>
      {error && <p role="alert" className="text-sm text-bad">{error}</p>}
      <div className="flex gap-2">
        <button className="btn-primary" disabled={busy}>{busy ? "Saving…" : "Save monitor"}</button>
        <button type="button" className="btn-ghost" onClick={onCancel}>Cancel</button>
      </div>
    </form>
  );
}
