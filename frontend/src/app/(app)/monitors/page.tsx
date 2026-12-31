"use client";

import Link from "next/link";
import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import MonitorForm from "@/components/MonitorForm";
import StatusBadge from "@/components/StatusBadge";
import { api } from "@/lib/api";
import { timeAgo } from "@/lib/format";
import type { Monitor, MonitorInput } from "@/types";

export default function MonitorsPage() {
  const qc = useQueryClient();
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<Monitor | null>(null);
  const [search, setSearch] = useState("");

  const { data, isLoading, error } = useQuery({
    queryKey: ["monitors", search],
    queryFn: () => api<{ monitors: Monitor[] }>(`/monitors?q=${encodeURIComponent(search)}`),
    refetchInterval: 10_000,
  });
  const refresh = () => qc.invalidateQueries();

  const create = useMutation({
    mutationFn: (v: MonitorInput) => api("/monitors", { method: "POST", body: JSON.stringify(v) }),
    onSuccess: () => { setAdding(false); refresh(); },
  });
  const update = useMutation({
    mutationFn: ({ id, v }: { id: string; v: MonitorInput }) => api(`/monitors/${id}`, { method: "PUT", body: JSON.stringify(v) }),
    onSuccess: () => { setEditing(null); refresh(); },
  });
  const toggle = useMutation({
    mutationFn: (m: Monitor) => api(`/monitors/${m.id}/${m.paused ? "resume" : "pause"}`, { method: "PATCH" }),
    onSuccess: refresh,
  });
  const remove = useMutation({
    mutationFn: (m: Monitor) => api(`/monitors/${m.id}`, { method: "DELETE" }),
    onSuccess: refresh,
  });

  const monitors = data?.monitors ?? [];
  const formOpen = adding || editing !== null;
  const activeMutation = editing ? update : create;
  const formError = activeMutation.error instanceof Error ? activeMutation.error.message : "";

  function closeForm() {
    setAdding(false);
    setEditing(null);
    create.reset();
    update.reset();
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold text-white">Monitors</h1>
        {!formOpen && <button className="btn-primary" onClick={() => setAdding(true)}>Add monitor</button>}
      </div>

      {formOpen && (
        <MonitorForm
          key={editing?.id ?? "new"}
          monitor={editing ?? undefined}
          busy={activeMutation.isPending}
          error={formError}
          onCancel={closeForm}
          onSubmit={(v) => (editing ? update.mutate({ id: editing.id, v }) : create.mutate(v))}
        />
      )}

      <input
        className="input max-w-sm" placeholder="Search by name or URL" aria-label="Search monitors"
        value={search} onChange={(e) => setSearch(e.target.value)}
      />

      {error && <p className="text-sm text-bad">Could not load monitors. Refresh to try again.</p>}
      {isLoading && <p className="text-sm text-muted">Loading monitors…</p>}

      {!isLoading && monitors.length === 0 && (
        <div className="rounded-2xl border border-dashed border-line p-8 text-center text-slate-300">
          {search ? "No monitors match your search." : "No monitors yet. Add one to start tracking uptime."}
        </div>
      )}

      {monitors.length > 0 && (
        <div className="overflow-x-auto rounded-2xl border border-line bg-card">
          <table className="w-full min-w-[820px] text-left text-sm">
            <thead className="border-b border-line text-muted">
              <tr>
                <th className="px-4 py-3 font-medium">Monitor</th>
                <th className="px-4 py-3 font-medium">Status</th>
                <th className="px-4 py-3 font-medium">Response</th>
                <th className="px-4 py-3 font-medium">Last check</th>
                <th className="px-4 py-3 font-medium">Interval</th>
                <th className="px-4 py-3 font-medium"><span className="sr-only">Actions</span></th>
              </tr>
            </thead>
            <tbody>
              {monitors.map((m) => (
                <tr key={m.id} className="border-b border-line last:border-0">
                  <td className="px-4 py-3">
                    <Link href={`/monitors/${m.id}`} className="font-medium text-white hover:text-accent">{m.name}</Link>
                    <p className="max-w-xs truncate text-muted">{m.method} {m.url}</p>
                    {m.group && <p className="text-xs text-muted">Group: {m.group}</p>}
                  </td>
                  <td className="px-4 py-3">
                    <StatusBadge status={m.status} />
                    {m.status === "down" && m.last_error && (
                      <p className="mt-0.5 max-w-[220px] truncate text-xs text-muted" title={m.last_error}>{m.last_error}</p>
                    )}
                  </td>
                  <td className="px-4 py-3 text-muted">{m.last_response_ms != null ? `${m.last_response_ms} ms` : "–"}</td>
                  <td className="px-4 py-3 text-muted">{m.paused ? "–" : timeAgo(m.last_checked_at)}</td>
                  <td className="px-4 py-3 text-muted">{m.interval_seconds / 60} min</td>
                  <td className="space-x-2 whitespace-nowrap px-4 py-3 text-right">
                    <button className="btn-ghost" onClick={() => { setAdding(false); setEditing(m); window.scrollTo({ top: 0, behavior: "smooth" }); }}>Edit</button>
                    <button className="btn-ghost" onClick={() => toggle.mutate(m)}>{m.paused ? "Resume" : "Pause"}</button>
                    <button
                      className="btn-ghost text-bad"
                      onClick={() => confirm(`Delete “${m.name}”? Its check history and incidents will be removed.`) && remove.mutate(m)}
                    >
                      Delete
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
