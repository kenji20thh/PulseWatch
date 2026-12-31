"use client";

import { useState, type FormEvent } from "react";
import { api, tokenStore } from "@/lib/api";
import { useAuth } from "@/lib/auth";

export default function SettingsPage() {
  const { user } = useAuth();
  const [name, setName] = useState(user?.name ?? "");
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [message, setMessage] = useState("");

  const [password, setPassword] = useState("");

  async function run(e: FormEvent, action: () => Promise<string>) {
    e.preventDefault();
    try {
      setMessage(await action());
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "Could not save.");
    }
  }

  return (
    <div className="max-w-md space-y-6">
      <h1 className="text-2xl font-semibold text-white">Settings</h1>
      <p role="status" className="sticky top-14 bg-bg py-1 text-sm text-slate-300 md:top-0">{message}</p>
      <form className="space-y-3" onSubmit={(e) => run(e, async () => {
        await api("/me", { method: "PATCH", body: JSON.stringify({ name }) });
        window.location.reload();
        return "Name saved.";
      })}>
        <label className="label" htmlFor="name">Name</label>
        <input id="name" className="input" required value={name} onChange={(e) => setName(e.target.value)} />
        <button className="btn-primary">Save name</button>
      </form>
      <form className="space-y-3 border-t border-line pt-6" onSubmit={(e) => run(e, async () => {
        const r = await api<{ token: string }>("/me/password", { method: "POST", body: JSON.stringify({ current, new: next }) });
        tokenStore.set(r.token);
        setCurrent(""); setNext("");
        return "Password changed. Other sessions and all API keys no longer work.";
      })}>
        <label className="label" htmlFor="current">Current password</label>
        <input id="current" type="password" className="input" required value={current} onChange={(e) => setCurrent(e.target.value)} />
        <label className="label" htmlFor="next">New password (at least 8 characters)</label>
        <input id="next" type="password" className="input" required minLength={8} value={next} onChange={(e) => setNext(e.target.value)} />
        <button className="btn-primary">Change password</button>
      </form>
      <form className="space-y-3 border-t border-line pt-6" onSubmit={(e) => run(e, async () => {
        if (!window.confirm("Delete your account and all its data? This cannot be undone.")) return "";
        await api("/me", { method: "DELETE", body: JSON.stringify({ password }) });
        tokenStore.clear();
        window.location.href = "/register";
        return "Account deleted.";
      })}>
        <h2 className="font-medium text-white">Delete account</h2>
        <p className="text-sm text-muted">This permanently removes your monitors, servers, incidents, status pages and API keys.</p>
        <label className="label" htmlFor="password">Your password</label>
        <input id="password" type="password" className="input" required value={password} onChange={(e) => setPassword(e.target.value)} />
        <button className="btn border border-line text-bad hover:bg-white/5">Delete account</button>
      </form>
    </div>
  );
}
