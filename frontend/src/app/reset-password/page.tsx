"use client";

import Link from "next/link";
import { useState, type FormEvent } from "react";
import { api, tokenStore } from "@/lib/api";

export default function ResetPasswordPage() {
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [done, setDone] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    if (password !== confirm) {
      setError("The passwords do not match.");
      return;
    }
    setBusy(true);
    try {
      const token = window.location.hash.slice(1);
      await api("/auth/password/reset", { method: "POST", body: JSON.stringify({ token, password }) });
      tokenStore.clear(); // any session in this browser is no longer valid
      setDone(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong. Try again.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center p-4">
      <div className="w-full max-w-sm space-y-4 rounded-2xl border border-line bg-card p-6">
        <h1 className="text-xl font-semibold text-white">Choose a new password</h1>
        {done ? (
          <>
            <p role="status" className="text-sm text-slate-300">Your password is changed and you are signed out everywhere.</p>
            {/* A full page load, so the app forgets the old session. */}
            <a href="/login" className="btn-primary w-full">Log in</a>
          </>
        ) : (
          <form onSubmit={onSubmit} className="space-y-4">
            <div>
              <label className="label" htmlFor="password">New password</label>
              <input id="password" type="password" autoComplete="new-password" className="input" value={password} onChange={(e) => setPassword(e.target.value)} minLength={8} required />
              <p className="mt-1 text-xs text-muted">At least 8 characters.</p>
            </div>
            <div>
              <label className="label" htmlFor="confirm">Repeat new password</label>
              <input id="confirm" type="password" autoComplete="new-password" className="input" value={confirm} onChange={(e) => setConfirm(e.target.value)} minLength={8} required />
            </div>
            {error && <p role="alert" className="rounded-md border border-bad/30 bg-bad/10 px-3 py-2 text-sm text-bad">{error}</p>}
            <button className="btn-primary w-full" disabled={busy}>
              {busy ? "Please wait…" : "Change password"}
            </button>
            <p className="text-center text-sm">
              <Link href="/forgot-password" className="text-accent hover:underline">Request a new link</Link>
            </p>
          </form>
        )}
      </div>
    </main>
  );
}
