import { createContext, useContext } from "react";
import type { ConnectionProfile } from "../lib/storage/connectionProfile";

export interface PortalStateValue {
  connectionProfile: ConnectionProfile | null;
  setConnectionProfile: (profile: ConnectionProfile | null) => void;
  activeProjectId: string;
  setActiveProjectId: (projectId: string) => void;
  selectedPath: string;
  setSelectedPath: (path: string) => void;
  recentProjects: string[];
  registerProject: (projectId: string) => void;
  requestLog: Array<{
    id: string;
    surface: string;
    path: string;
    status: "success" | "error";
    summary: string;
  }>;
  pushRequestLog: (entry: {
    surface: string;
    path: string;
    status: "success" | "error";
    summary: string;
  }) => void;
}

export const PortalContext = createContext<PortalStateValue | null>(null);

export function usePortalState() {
  const value = useContext(PortalContext);
  if (!value) {
    throw new Error("PortalContext is not available");
  }
  return value;
}