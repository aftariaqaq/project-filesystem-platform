import { Navigate, Outlet, Route, Routes } from "react-router-dom";
import type { ConnectionProfile } from "../lib/storage/connectionProfile";
import { ConnectPage } from "../features/connect/ConnectPage";
import { AppShell } from "../components/layout/AppShell";
import { OverviewPage } from "../features/overview/OverviewPage";
import { OperationsPage } from "../features/operations/OperationsPage";
import { ProjectsPage } from "../features/projects/ProjectsPage";
import { WorkspacePage } from "../features/workspace/WorkspacePage";

interface AppRouterProps {
  connectionProfile: ConnectionProfile | null;
  onConnected: (profile: ConnectionProfile) => void;
}

function PlaceholderPage({ title }: { title: string }) {
  return (
    <section className="panel-card">
      <p className="panel-eyebrow">Portal Area</p>
      <h2>{title}</h2>
      <p className="panel-copy">This section is wired into the standalone frontend project and will be expanded in the next implementation slices.</p>
    </section>
  );
}

export function AppRouter({ connectionProfile, onConnected }: AppRouterProps) {
  if (!connectionProfile) {
    return (
      <Routes>
        <Route path="/connect" element={<ConnectPage onConnected={onConnected} />} />
        <Route path="*" element={<Navigate to="/connect" replace />} />
      </Routes>
    );
  }

  return (
    <Routes>
      <Route path="/connect" element={<Navigate to="/app/overview" replace />} />
      <Route
        path="/app"
        element={
          <AppShell>
            <Outlet />
          </AppShell>
        }
      >
        <Route path="overview" element={<OverviewPage />} />
        <Route path="projects" element={<ProjectsPage />} />
        <Route path="workspace" element={<WorkspacePage />} />
        <Route path="operations" element={<OperationsPage />} />
        <Route index element={<Navigate to="/app/overview" replace />} />
      </Route>
      <Route path="*" element={<Navigate to="/app/overview" replace />} />
    </Routes>
  );
}