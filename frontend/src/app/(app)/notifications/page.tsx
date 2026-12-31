"use client";

import { useMutation, useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { formatDateTime } from "@/lib/format";

type Data = { email_alerts: boolean; smtp: boolean; recent: { id: number; subject: string; created_at: string; sent_at: string | null }[] };

export default function NotificationsPage() {
  const { data, error, refetch } = useQuery({ queryKey: ["notifications"], queryFn: () => api<Data>("/notifications") });
  const save = useMutation({
    mutationFn: (email_alerts: boolean) => api("/notifications", { method: "PUT", body: JSON.stringify({ email_alerts }) }),
    onSuccess: () => refetch(),
  });

  return (
    <div className="max-w-2xl space-y-6">
      <h1 className="text-2xl font-semibold text-white">Notifications</h1>
      {(error || save.error) && <p className="text-sm text-bad">{(error || save.error)?.message}</p>}
      {!data ? !error && <p className="text-sm text-muted">Loading…</p> : (
        <>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={data.email_alerts} disabled={save.isPending} onChange={(e) => save.mutate(e.target.checked)} />
            Email me about incidents and server alerts
          </label>
          {!data.smtp && <p className="text-sm text-bad">Email is not set up on this server, so nothing will be delivered.</p>}
          <h2 className="font-medium text-white">Recent emails</h2>
          {data.recent.length === 0 && <p className="text-sm text-muted">No alerts yet.</p>}
          <ul className="divide-y divide-line">
            {data.recent.map((n) => (
              <li key={n.id} className="py-2 text-sm">
                <p>{n.subject}</p>
                <p className="text-muted">{formatDateTime(n.created_at)}, {n.sent_at ? "sent" : "not sent yet"}</p>
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}
