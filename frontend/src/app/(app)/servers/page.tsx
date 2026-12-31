"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { timeAgo } from "@/lib/format";
import type { Server } from "@/types";

export default function ServersPage() {
  const { data, isLoading, error } = useQuery({
    queryKey: ["servers"],
    queryFn: () => api<{ servers: Server[] }>("/servers"),
    refetchInterval: 15_000,
  });
  const servers = data?.servers ?? [];

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold text-white">Servers</h1>
      {error && <p className="text-sm text-bad">Could not load servers. Refresh to try again.</p>}
      {isLoading && <p className="text-sm text-muted">Loading servers…</p>}
      {data && servers.length === 0 && (
        <p className="rounded-2xl border border-dashed border-line p-8 text-center text-slate-300">
          No servers yet. Run the agent on a Linux machine: <code>go run ./agent</code>
        </p>
      )}
      <div className="grid gap-3 md:grid-cols-2">
        {servers.map((s) => (
          <Link key={s.id} href={`/servers/${s.id}`} className="rounded-2xl border border-line bg-card p-4 hover:border-accent">
            <div className="flex justify-between gap-2">
              <span className="truncate font-medium text-white">{s.name}</span>
              <span className={`text-sm ${s.online ? "text-ok" : "text-bad"}`}>{s.online ? "Online" : "Offline"}</span>
            </div>
            <p className="mt-1 text-sm text-muted">Last seen {timeAgo(s.last_seen_at)}</p>
          </Link>
        ))}
      </div>
    </div>
  );
}
