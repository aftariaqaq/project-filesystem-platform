export const CONNECTION_PROFILE_STORAGE_KEY = "project-filesystem-connection-profile";
export const DEFAULT_API_BASE_URL =
  import.meta.env.VITE_DEFAULT_API_BASE_URL || "http://127.0.0.1:9424";

export type Surface = "control" | "data" | "collection" | "admin";

export interface ConnectionProfile {
  baseUrl: string;
  tokens: Record<Surface, string>;
}

export function loadConnectionProfile(): ConnectionProfile | null {
  const raw = window.localStorage.getItem(CONNECTION_PROFILE_STORAGE_KEY);
  if (!raw) {
    return null;
  }

  try {
    const parsed = JSON.parse(raw) as ConnectionProfile;
    if (!parsed.baseUrl || !parsed.tokens) {
      return null;
    }
    return parsed;
  } catch {
    return null;
  }
}

export function saveConnectionProfile(profile: ConnectionProfile): ConnectionProfile {
  window.localStorage.setItem(CONNECTION_PROFILE_STORAGE_KEY, JSON.stringify(profile));
  return profile;
}

export function clearConnectionProfile() {
  window.localStorage.removeItem(CONNECTION_PROFILE_STORAGE_KEY);
}

export function createDefaultConnectionProfile(): ConnectionProfile {
  return {
    baseUrl: DEFAULT_API_BASE_URL,
    tokens: {
      control: "",
      data: "",
      collection: "",
      admin: ""
    }
  };
}