"use client";

import Link from "next/link";
import { useState, type FormEvent } from "react";
import { api } from "@/lib/api";

export default function ForgotPasswordPage() {
  const [email, setEmail] = useState("");
  const [sent, setSent] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      await api("/auth/password/forgot", { method: "POST", body: JSON.stringify({ email }) });
      setSent(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong. Try again.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center p-4">
      <div className="w-full max-w-sm space-y-4 rounded-2xl border border-line bg-card p-6">
        <h1 className="text-xl font-semibold text-white">Reset your password</h1>
        {sent ? (
          <p role="status" className="text-sm text-slate-300">
            If an account exists for {email}, we sent it a reset link. The link works for 1 hour.
          </p>
        ) : (
          <form onSubmit={onSubmit} className="space-y-4">
            <div>
              <label className="label" htmlFor="email">Email</label>
              <input id="email" type="email" className="input" value={email} onChange={(e) => setEmail(e.target.value)} required />
            </div>
            {error && <p role="alert" className="rounded-md border border-bad/30 bg-bad/10 px-3 py-2 text-sm text-bad">{error}</p>}
            <button className="btn-primary w-full" disabled={busy}>
              {busy ? "Please wait…" : "Send reset link"}
            </button>
          </form>
        )}
        <p className="text-center text-sm">
          <Link href="/login" className="text-accent hover:underline">Back to log in</Link>
        </p>
      </div>
    </main>
  );
}
