"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { IncidentStatus, SeverityBadge } from "@/components/IncidentBadge";
import { api } from "@/lib/api";
import { formatDateTime, formatDuration } from "@/lib/format";
import type { Incident, IncidentUpdate } from "@/types";

export default function IncidentDetailPage() {
  const { id } = useParams<{ id: string }>();
  const qc = useQueryClient();
  const [note, setNote] = useState("");

  const { data, isError } = useQuery({
    queryKey: ["incident", id],
    queryFn: () => api<{ incident: Incident; updates: IncidentUpdate[] }>(`/incidents/${id}`),
    refetchInterval: 10_000,
  });
  const addNote = useMutation({
    mutationFn: (message: string) => api(`/incidents/${id}/updates`, { method: "POST", body: JSON.stringify({ message }) }),
    onSuccess: () => { setNote(""); qc.invalidateQueries({ queryKey: ["incident", id] }); },
  });

  if (isError) {
    return (
      <div className="space-y-3">
        <p className="text-bad">This incident doesn’t exist or you don’t have access to it.</p>
        <Link href="/incidents" className="text-accent hover:underline">Back to incidents</Link>
      </div>
    );
  }
  if (!data) return <p className="text-sm text-muted">Loading…</p>;

  const { incident: i, updates } = data;
  function submit(e: FormEvent) {
    e.preventDefault();
    if (note.trim()) addNote.mutate(note.trim());
  }

  return (
    <div className="space-y-6">
      <div>
        <Link href="/incidents" className="text-sm text-muted hover:text-white">← Incidents</Link>
        <div className="mt-2 flex flex-wrap items-center gap-3">
          <h1 className="text-2xl font-semibold text-white">{i.title}</h1>
          <SeverityBadge severity={i.severity} />
          <IncidentStatus status={i.status} />
        </div>
        {i.description && <p className="mt-2 text-sm text-slate-300">{i.description}</p>}
      </div>

      <dl className="grid grid-cols-2 gap-4 rounded-2xl border border-line bg-card p-4 text-sm lg:grid-cols-4">
        <div>
          <dt className="text-muted">Monitor</dt>
          <dd className="mt-0.5 truncate text-white">
            <Link href={`/monitors/${i.monitor_id}`} className="hover:text-accent">{i.monitor_name}</Link>
          </dd>
        </div>
        <div>
          <dt className="text-muted">Started</dt>
          <dd className="mt-0.5 text-white">{formatDateTime(i.started_at)}</dd>
        </div>
        <div>
          <dt className="text-muted">{i.resolved_at ? "Resolved" : "Resolution"}</dt>
          <dd className="mt-0.5 text-white">{i.resolved_at ? formatDateTime(i.resolved_at) : "Ongoing"}</dd>
        </div>
        <div>
          <dt className="text-muted">Duration</dt>
          <dd className="mt-0.5 text-white">{formatDuration(i.duration_seconds)}</dd>
        </div>
      </dl>

      <section>
        <h2 className="mb-3 text-lg font-semibold text-white">Timeline</h2>
        <ol className="space-y-4 border-l border-line pl-5">
          {updates.map((u) => (
            <li key={u.id} className="relative">
              <span className={`absolute -left-[26px] top-1.5 h-2.5 w-2.5 rounded-full ${u.kind === "note" ? "bg-accent" : "bg-muted"}`} aria-hidden />
              <p className="text-xs text-muted">
                {formatDateTime(u.created_at)} · {u.kind === "note" ? `Note from ${u.author_name || "a team member"}` : "Automatic update"}
              </p>
              <p className="mt-0.5 whitespace-pre-wrap text-sm text-slate-200">{u.message}</p>
            </li>
          ))}
        </ol>
      </section>

      <form onSubmit={submit} className="space-y-3 rounded-2xl border border-line bg-card p-4">
        <label htmlFor="note" className="label">Add an update or explanation</label>
        <textarea id="note" className="input min-h-24" maxLength={2000} value={note}
          onChange={(e) => setNote(e.target.value)} placeholder="What happened, what you’re doing about it, or the root cause…" />
        {addNote.isError && <p role="alert" className="text-sm text-bad">Could not save the update. Try again.</p>}
        <button className="btn-primary" disabled={addNote.isPending || !note.trim()}>
          {addNote.isPending ? "Saving…" : "Post update"}
        </button>
      </form>
    </div>
  );
}
