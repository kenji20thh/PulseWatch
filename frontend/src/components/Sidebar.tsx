"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";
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
      <span className="h-2.5 w-2.5 rounded-full bg-accent" aria-hidden /> PulseWatch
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
        className={`fixed inset-y-0 left-0 z-40 flex w-64 max-w-[80vw] flex-col overflow-y-auto border-r border-line bg-card p-4 transition-[transform,visibility] motion-reduce:transition-none md:visible md:static md:w-56 md:shrink-0 md:translate-x-0 ${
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
          {items.map((it) =>
            it.href ? (
              <Link
                key={it.label} href={it.href} onClick={() => setOpen(false)}
                className={`block rounded-md px-2 py-2.5 text-sm md:py-1.5 ${pathname.startsWith(it.href) ? "bg-accent/15 text-white" : "text-muted hover:text-white"}`}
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
    </>
  );
}
