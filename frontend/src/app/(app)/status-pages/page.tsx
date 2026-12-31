"use client";

import Link from "next/link";
import { useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { Monitor } from "@/types";

export default function StatusPagesPage() {
  const [title, setTitle] = useState("");
  const [slug, setSlug] = useState("");
  const [ids, setIds] = useState<string[]>([]);
  const pages = useQuery({
    queryKey: ["status-pages"],
    queryFn: () => api<{ pages: { id: string; title: string; slug: string }[] }>("/status-pages"),
  });
  const monitors = useQuery({ queryKey: ["monitors", "picker"], queryFn: () => api<{ monitors: Monitor[] }>("/monitors") });
  const create = useMutation({
    mutationFn: () => api("/status-pages", { method: "POST", body: JSON.stringify({ title, slug, monitor_ids: ids }) }),
    onSuccess: () => { setTitle(""); setSlug(""); setIds([]); pages.refetch(); },
  });
  const remove = useMutation({ mutationFn: (id: string) => api(`/status-pages/${id}`, { method: "DELETE" }), onSuccess: () => pages.refetch() });
  const problem = pages.error || monitors.error || create.error || remove.error;

  return (
    <div className="max-w-2xl space-y-6">
      <h1 className="text-2xl font-semibold text-white">Status pages</h1>
      {problem && <p className="text-sm text-bad">{problem.message}</p>}
      {pages.data?.pages.length === 0 && <p className="text-sm text-muted">No status pages yet. Create one below.</p>}
      <ul className="divide-y divide-line">
        {pages.data?.pages.map((p) => (
          <li key={p.id} className="flex items-center justify-between gap-2 py-2 text-sm">
            <Link href={`/status/${p.slug}`} target="_blank" className="underline">{p.title} (/status/{p.slug})</Link>
            <button className="btn-ghost" onClick={() => confirm(`Delete ${p.title}?`) && remove.mutate(p.id)}>Delete</button>
          </li>
        ))}
      </ul>
      <form className="space-y-3 border-t border-line pt-6" onSubmit={(e) => { e.preventDefault(); create.mutate(); }}>
        <input className="input" aria-label="Title" placeholder="Title" required maxLength={100} value={title} onChange={(e) => setTitle(e.target.value)} />
        <input className="input" aria-label="Address" placeholder="Address, e.g. my-company" required pattern="[a-z0-9\-]{3,50}" value={slug} onChange={(e) => setSlug(e.target.value)} />
        <fieldset className="space-y-1">
          <legend className="label">Monitors to show (their names will be public)</legend>
          {monitors.data?.monitors.map((m) => (
            <label key={m.id} className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={ids.includes(m.id)} onChange={(e) => setIds(e.target.checked ? [...ids, m.id] : ids.filter((i) => i !== m.id))} />
              {m.name}
            </label>
          ))}
        </fieldset>
        <button className="btn-primary" disabled={!ids.length || create.isPending}>Create page</button>
      </form>
    </div>
  );
}
