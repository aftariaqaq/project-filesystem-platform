import type { ReactNode } from "react";
import { Sidebar } from "./Sidebar";
import { ContextPanel } from "./ContextPanel";

export function AppShell({ children }: { children: ReactNode }) {
  return (
    <main className="shell">
      <Sidebar />
      <section className="shell-main">{children}</section>
      <ContextPanel />
    </main>
  );
}