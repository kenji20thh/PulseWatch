"use client";

import { useRouter } from "next/navigation";
import { useEffect, type ReactNode } from "react";
import Sidebar from "@/components/Sidebar";
import VerifyBanner from "@/components/VerifyBanner";
import { useAuth } from "@/lib/auth";

export default function AppLayout({ children }: { children: ReactNode }) {
  const { user, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!loading && !user) router.replace("/login");
  }, [user, loading, router]);

  if (loading || !user) return <div className="p-8 text-sm text-muted">Loading…</div>;

  return (
    <div className="flex min-h-screen flex-col md:flex-row">
      <Sidebar />
      <main className="min-w-0 flex-1 p-4 md:p-8">
        <VerifyBanner />
        {children}
      </main>
    </div>
  );
}
