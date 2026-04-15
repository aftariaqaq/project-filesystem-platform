import { create } from "zustand";
import { persist } from "zustand/middleware";
import type { ConnectionConfig } from "@/types";

interface ConfigState extends ConnectionConfig {
  currentProjectId: string;
  selectedPath: string;
  updateConfig: (config: Partial<ConnectionConfig>) => void;
  resetToDefault: () => void;
  clearConfig: () => void;
  setCurrentProjectId: (projectId: string) => void;
  setSelectedPath: (path: string) => void;
}

const DEFAULT_CONFIG: ConnectionConfig = {
  apiBaseUrl: "/api",
  controlToken: "",
  dataToken: "",
  collectionToken: "",
  adminToken: ""
};

const EMPTY_CONFIG: ConnectionConfig = {
  apiBaseUrl: "",
  controlToken: "",
  dataToken: "",
  collectionToken: "",
  adminToken: ""
};

export const useConfigStore = create<ConfigState>()(
  persist(
    (set) => ({
      ...DEFAULT_CONFIG,
      currentProjectId: "",
      selectedPath: "/workspace",
      updateConfig: (config) => set((state) => ({ ...state, ...config })),
      resetToDefault: () => set((state) => ({ ...state, ...DEFAULT_CONFIG })),
      clearConfig: () => set((state) => ({ ...state, ...EMPTY_CONFIG })),
      setCurrentProjectId: (projectId) => set({ currentProjectId: projectId }),
      setSelectedPath: (path) => set({ selectedPath: path })
    }),
    {
      name: "fs-console-config"
    }
  )
);