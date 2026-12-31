"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { useAuth } from "@/lib/auth";
import Pulse from "./Pulse";

export default function AuthForm({ mode }: { mode: "login" | "register" }) {
  const { login, register } = useAuth();
  const router = useRouter();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const isLogin = mode === "login";

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      if (isLogin) await login(email, password);
      else await register(name, email, password);
      router.replace("/overview");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong. Try again.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="grid min-h-screen lg:grid-cols-2">
      <section className="hidden flex-col justify-center border-r border-line bg-card p-16 lg:flex">
        <Pulse className="w-full max-w-md text-ok" />
        <h2 className="mt-8 max-w-md text-4xl font-semibold leading-tight text-white">Know your site is down before your visitors do.</h2>
        <p className="mt-4 max-w-md text-muted">Uptime checks, response times, incidents and public status pages in one place.</p>
      </section>
      <div className="flex items-center justify-center p-4">
      <form onSubmit={onSubmit} className="w-full max-w-sm space-y-5 rounded-2xl border border-line bg-card p-8">
        <div>
          <h1 className="text-xl font-semibold text-white">{isLogin ? "Log in to PulseWatch" : "Create your account"}</h1>
          <p className="mt-1 text-sm text-muted">
            {isLogin ? "Check on your sites, APIs and servers." : "Start monitoring in a few minutes."}
          </p>
        </div>

        {!isLogin && (
          <div>
            <label className="label" htmlFor="name">Name</label>
            <input id="name" className="input" value={name} onChange={(e) => setName(e.target.value)} required />
          </div>
        )}
        <div>
          <label className="label" htmlFor="email">Email</label>
          <input id="email" type="email" className="input" value={email} onChange={(e) => setEmail(e.target.value)} required />
        </div>
        <div>
          <label className="label" htmlFor="password">Password</label>
          <input
            id="password" type="password" className="input" value={password}
            onChange={(e) => setPassword(e.target.value)} minLength={isLogin ? undefined : 8} required
          />
          {!isLogin && <p className="mt-1 text-xs text-muted">At least 8 characters.</p>}
          {isLogin && (
            <p className="mt-1.5 text-right text-sm">
              <Link href="/forgot-password" className="text-accent hover:underline">Forgot your password?</Link>
            </p>
          )}
        </div>

        {error && <p role="alert" className="rounded-md border border-bad/30 bg-bad/10 px-3 py-2 text-sm text-bad">{error}</p>}

        <button className="btn-primary w-full" disabled={busy}>
          {busy ? "Please wait…" : isLogin ? "Log in" : "Create account"}
        </button>

        <p className="text-center text-sm text-muted">
          {isLogin ? "New to PulseWatch? " : "Already have an account? "}
          <Link href={isLogin ? "/register" : "/login"} className="text-accent hover:underline">
            {isLogin ? "Create an account" : "Log in"}
          </Link>
        </p>
      </form>
      </div>
    </main>
  );
}
