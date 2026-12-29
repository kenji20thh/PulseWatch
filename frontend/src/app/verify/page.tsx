"use client";

import { useState } from "react";
import { api } from "@/lib/api";

export default function VerifyPage() {
  const [message, setMessage] = useState("");

  async function verify() {
    try {
      await api("/auth/verify", { method: "POST", body: JSON.stringify({ token: window.location.hash.slice(1) }) });
      setMessage("Your email is verified.");
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Verification failed.");
    }
  }

  return (
    <main className="mx-auto max-w-sm space-y-4 p-8 text-center">
      <h1 className="text-xl font-semibold text-white">Verify your email</h1>
      <button className="btn-primary" onClick={verify}>Verify</button>
      <p className="text-sm text-slate-300" role="status">{message}</p>
      <a href="/overview" className="text-sm text-muted hover:text-white">Go to PulseWatch</a>
    </main>
  );
}
