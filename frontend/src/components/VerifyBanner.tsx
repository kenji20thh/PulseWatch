"use client";

import { useState } from "react";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth";

export default function VerifyBanner() {
  const { user } = useAuth();
  const [message, setMessage] = useState("");
  if (!user || user.email_verified) return null;

  async function send() {
    try {
      await api("/auth/verify/send", { method: "POST" });
      setMessage("Sent. Check your inbox and spam.");
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "Could not send the email.");
    }
  }

  return (
    <div className="mb-6 flex flex-wrap items-center gap-3 rounded-2xl border border-line bg-card p-4 text-sm">
      <span>Verify your email to receive alerts.</span>
      <button className="btn-ghost" onClick={send}>Send verification email</button>
      <span className="text-muted" role="status">{message}</span>
    </div>
  );
}
