"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useAuth } from "@/lib/auth";

const items = [
  { label: "Overview", href: "/overview" },
  { label: "Monitors", href: "/monitors" },
  { label: "Servers", href: "/servers" },
  { label: "Incidents", href: "/incidents" },
  { label: "Status Pages" },
  { label: "Notifications" },
  { label: "API Keys" },
  { label: "Settings" },
];

export default function Sidebar() {
  const pathname = usePathname();
  const { user, logout } = useAuth();

  return (
    <aside className="flex w-56 shrink-0 flex-col border-r border-line bg-card p-4">
      <div className="mb-6 flex items-center gap-2 px-2 text-lg font-semibold text-white">
        <span className="h-2.5 w-2.5 rounded-full bg-accent" aria-hidden /> PulseWatch
      </div>
      <nav className="flex-1 space-y-1">
        {items.map((it) =>
          it.href ? (
            <Link
              key={it.label} href={it.href}
              className={`block rounded-md px-2 py-1.5 text-sm ${pathname.startsWith(it.href) ? "bg-accent/15 text-white" : "text-muted hover:text-white"}`}
            >
              {it.label}
            </Link>
          ) : (
            <span key={it.label} className="flex items-center justify-between px-2 py-1.5 text-sm text-muted/50" aria-disabled>
              {it.label} <span className="text-xs">Soon</span>
            </span>
          )
        )}
      </nav>
      <div className="border-t border-line pt-3">
        <p className="truncate px-2 text-sm text-slate-300">{user?.name}</p>
        <p className="truncate px-2 text-xs text-muted">{user?.email}</p>
        <button onClick={logout} className="mt-2 w-full rounded-md px-2 py-1.5 text-left text-sm text-muted hover:text-white">
          Log out
        </button>
      </div>
    </aside>
  );
}
