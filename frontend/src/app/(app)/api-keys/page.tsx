"use client";

import { useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { formatDateTime } from "@/lib/format";

export default function ApiKeysPage() {
  const [name, setName] = useState("");
  const { data, error, refetch } = useQuery({
    queryKey: ["api-keys"],
    queryFn: () => api<{ keys: { id: string; name: string; created_at: string }[] }>("/api-keys"),
  });
  const create = useMutation({
    mutationFn: () => api<{ key: string }>("/api-keys", { method: "POST", body: JSON.stringify({ name }) }),
    onSuccess: () => { setName(""); refetch(); },
  });
  const revoke = useMutation({ mutationFn: (id: string) => api(`/api-keys/${id}`, { method: "DELETE" }), onSuccess: () => refetch() });
  const problem = error || create.error || revoke.error;

  return (
    <div className="max-w-2xl space-y-6">
      <h1 className="text-2xl font-semibold text-white">API keys</h1>
      <p className="text-sm text-muted">
        Keys are read-only but can see all your data, including monitor request headers. Send one as <code>Authorization: Bearer pw_…</code>
      </p>
      {problem && <p className="text-sm text-bad">{problem.message}</p>}
      <form className="flex gap-2" onSubmit={(e) => { e.preventDefault(); create.mutate(); }}>
        <input className="input" aria-label="Key name" placeholder="Key name" required maxLength={100} value={name} onChange={(e) => setName(e.target.value)} />
        <button className="btn-primary shrink-0" disabled={create.isPending}>Create key</button>
      </form>
      {create.data && (
        <p className="break-all rounded-md border border-line bg-card p-3 text-sm" role="status">
          Copy this now, it won’t be shown again: <code>{create.data.key}</code>
        </p>
      )}
      {data?.keys.length === 0 && <p className="text-sm text-muted">No keys yet.</p>}
      <ul className="divide-y divide-line">
        {data?.keys.map((k) => (
          <li key={k.id} className="flex items-center justify-between gap-2 py-2 text-sm">
            <span>{k.name} <span className="text-muted">created {formatDateTime(k.created_at)}</span></span>
            <button className="btn-ghost" onClick={() => confirm(`Revoke ${k.name}?`) && revoke.mutate(k.id)}>Revoke</button>
          </li>
        ))}
      </ul>
    </div>
  );
}
