import { useMemo, useState } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { BrowserRouter } from "react-router-dom";
import { AppRouter } from "./app/router";
import { PortalContext } from "./app/portalContext";
import {
  loadConnectionProfile,
  type ConnectionProfile
} from "./lib/storage/connectionProfile";

export function App() {
  const queryClient = useMemo(() => new QueryClient(), []);
  const [connectionProfile, setConnectionProfile] = useState<ConnectionProfile | null>(() =>
    loadConnectionProfile()
  );
  const [activeProjectId, setActiveProjectId] = useState("");
  const [selectedPath, setSelectedPath] = useState("/workspace");
  const [recentProjects, setRecentProjects] = useState<string[]>([]);
  const [requestLog, setRequestLog] = useState<
    Array<{
      id: string;
      surface: string;
      path: string;
      status: "success" | "error";
      summary: string;
    }>
  >([]);

  return (
    <QueryClientProvider client={queryClient}>
      <PortalContext.Provider
        value={{
          connectionProfile,
          setConnectionProfile,
          activeProjectId,
          setActiveProjectId,
          selectedPath,
          setSelectedPath,
          recentProjects,
          registerProject: (projectId) =>
            setRecentProjects((current) =>
              current.includes(projectId) ? current : [...current, projectId]
            ),
          requestLog,
          pushRequestLog: (entry) =>
            setRequestLog((current) => [
              {
                id: `${Date.now()}-${current.length}`,
                ...entry
              },
              ...current
            ].slice(0, 12))
        }}
      >
        <BrowserRouter>
          <AppRouter connectionProfile={connectionProfile} onConnected={setConnectionProfile} />
        </BrowserRouter>
      </PortalContext.Provider>
    </QueryClientProvider>
  );
}