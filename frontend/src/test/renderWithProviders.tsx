import { useMemo, useState, type ReactElement } from "react";
import { render } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter } from "react-router-dom";
import { PortalContext, type PortalStateValue } from "../app/portalContext";
import type { ConnectionProfile } from "../lib/storage/connectionProfile";

const defaultProfile: ConnectionProfile = {
  baseUrl: "http://127.0.0.1:9424",
  tokens: {
    control: "control-token",
    data: "data-token",
    collection: "collection-token",
    admin: "admin-token"
  }
};

export function renderWithProviders(
  ui: ReactElement,
  overrides: Partial<PortalStateValue> = {}
) {
  return render(
    <TestProviders overrides={overrides}>{ui}</TestProviders>
  );
}

function TestProviders({
  children,
  overrides
}: {
  children: ReactElement;
  overrides: Partial<PortalStateValue>;
}) {
  const queryClient = useMemo(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: {
            retry: false
          }
        }
      }),
    []
  );

  const [connectionProfile, setConnectionProfileState] = useState<ConnectionProfile | null>(
    overrides.connectionProfile ?? defaultProfile
  );
  const [activeProjectId, setActiveProjectIdState] = useState(
    overrides.activeProjectId ?? ""
  );
  const [selectedPath, setSelectedPathState] = useState(
    overrides.selectedPath ?? "/workspace"
  );
  const [recentProjects, setRecentProjects] = useState(
    overrides.recentProjects ?? []
  );
  const [requestLog, setRequestLog] = useState(overrides.requestLog ?? []);

  const value: PortalStateValue = {
    connectionProfile,
    setConnectionProfile: (profile) => {
      setConnectionProfileState(profile);
      overrides.setConnectionProfile?.(profile);
    },
    activeProjectId,
    setActiveProjectId: (projectId) => {
      setActiveProjectIdState(projectId);
      overrides.setActiveProjectId?.(projectId);
    },
    selectedPath,
    setSelectedPath: (path) => {
      setSelectedPathState(path);
      overrides.setSelectedPath?.(path);
    },
    recentProjects,
    registerProject: (projectId) => {
      setRecentProjects((current) =>
        current.includes(projectId) ? current : [...current, projectId]
      );
      overrides.registerProject?.(projectId);
    },
    requestLog,
    pushRequestLog: (entry) => {
      setRequestLog((current) => [
        {
          id: `${Date.now()}-${current.length}`,
          ...entry
        },
        ...current
      ].slice(0, 12));
      overrides.pushRequestLog?.(entry);
    }
  };

  return (
    <QueryClientProvider client={queryClient}>
      <PortalContext.Provider value={value}>
        <MemoryRouter>{children}</MemoryRouter>
      </PortalContext.Provider>
    </QueryClientProvider>
  );
}