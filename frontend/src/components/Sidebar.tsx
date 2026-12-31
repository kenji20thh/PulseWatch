"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";
import { useAuth } from "@/lib/auth";
import Pulse from "./Pulse";

const icons: Record<string, string> = {
  Overview: "M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z",
  Monitors: "M3 12h4l3-8 4 16 3-8h4",
  Servers: "M4 4h16v6H4zM4 14h16v6H4zM8 7h.01M8 17h.01",
  Incidents: "M12 3l10 18H2zM12 10v4M12 17h.01",
  "Status Pages": "M12 3a9 9 0 100 18 9 9 0 000-18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18",
  Notifications: "M6 9a6 6 0 0112 0c0 6 2 7 2 8H4c0-1 2-2 2-8M10 21h4",
  "API Keys": "M8 11a4 4 0 100 8 4 4 0 000-8zM11 12l9-9M16 7l3 3",
  Settings: "M4 7h10M18 7h2M4 17h2M10 17h10M16 5v4M8 15v4",
};

const items = [
  { label: "Overview", href: "/overview" },
  { label: "Monitors", href: "/monitors" },
  { label: "Servers", href: "/servers" },
  { label: "Incidents", href: "/incidents" },
  { label: "Status Pages", href: "/status-pages" },
  { label: "Notifications", href: "/notifications" },
  { label: "API Keys", href: "/api-keys" },
  { label: "Settings", href: "/settings" },
];

export default function Sidebar() {
  const pathname = usePathname();
  const { user, logout } = useAuth();
  const [open, setOpen] = useState(false); // phones only; always visible from md up

  // Close the menu after moving to another page.
  useEffect(() => setOpen(false), [pathname]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open]);

  const brand = (
    <div className="flex items-center gap-2 px-2 text-lg font-semibold text-white">
      <Pulse className="h-5 w-10 text-ok" /> PulseWatch
    </div>
  );

  return (
    <>
      <header className="sticky top-0 z-20 flex items-center justify-between border-b border-line bg-card px-2 py-2 md:hidden">
        {brand}
        <button className="btn-ghost" onClick={() => setOpen(true)} aria-expanded={open} aria-controls="sidebar">
          Menu
        </button>
      </header>
      {open && <div className="fixed inset-0 z-30 bg-black/60 md:hidden" onClick={() => setOpen(false)} aria-hidden />}
      <aside
        id="sidebar"
        className={`fixed inset-y-0 left-0 z-40 flex w-64 max-w-[80vw] flex-col overflow-y-auto border-r border-line bg-card p-4 transition-[transform,visibility] motion-reduce:transition-none md:visible md:sticky md:top-0 md:h-screen md:w-60 md:shrink-0 md:translate-x-0 ${
          open ? "visible translate-x-0" : "invisible -translate-x-full"
        }`}
      >
        <div className="mb-6 flex items-center justify-between">
          {brand}
          <button className="rounded-md px-2 py-1 text-sm text-muted hover:text-white md:hidden" onClick={() => setOpen(false)}>
            Close
          </button>
        </div>
        <nav className="flex-1 space-y-1">
          {items.map((it) => (
            <Link
              key={it.label} href={it.href} onClick={() => setOpen(false)}
              className={`flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium ${pathname.startsWith(it.href) ? "bg-accent/20 text-white" : "text-muted hover:bg-white/5 hover:text-white"}`}
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" className="h-5 w-5 shrink-0" aria-hidden>
                <path d={icons[it.label]} />
              </svg>
              {it.label}
            </Link>
          ))}
        </nav>
        <div className="border-t border-line pt-3">
          <p className="truncate px-2 text-sm text-slate-300">{user?.name}</p>
          <p className="truncate px-2 text-xs text-muted">{user?.email}</p>
          <button onClick={logout} className="mt-2 w-full rounded-md px-2 py-1.5 text-left text-sm text-muted hover:text-white">
            Log out
          </button>
        </div>
      </aside>
    </>
  );
}
