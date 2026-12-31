"use client";

import { useParams } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";

const labels: Record<string, string> = { up: "Operational", degraded: "Slow", down: "Down", paused: "Paused", pending: "Not checked yet" };

export default function PublicStatusPage() {
  const { slug } = useParams<{ slug: string }>();
  const { data, error } = useQuery({
    queryKey: ["public-status", slug],
    queryFn: () => api<{ title: string; monitors: { name: string; status: string }[] }>(`/status/${slug}`),
    refetchInterval: 30_000,
  });

  return (
    <main className="mx-auto max-w-xl space-y-4 p-6">
      {error && <p className="text-bad">{error.message}</p>}
      {!data && !error && <p className="text-muted">Loading…</p>}
      {data && (
        <>
          <h1 className="text-2xl font-semibold text-white">{data.title}</h1>
          <ul className="divide-y divide-line">
            {data.monitors.map((m, i) => (
              <li key={i} className="flex justify-between gap-3 py-3">
                <span>{m.name}</span>
                <span className={m.status === "up" ? "text-ok" : m.status === "down" ? "text-bad" : "text-muted"}>{labels[m.status] ?? m.status}</span>
              </li>
            ))}
          </ul>
        </>
      )}
    </main>
  );
}
