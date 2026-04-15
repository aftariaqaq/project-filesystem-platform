import type { SurfaceClient } from "./types";
import type { ConnectionProfile } from "../storage/connectionProfile";
import { createHttpClient } from "./http";

export function createSurfaceClients(profile: ConnectionProfile, fetcher?: typeof fetch): Record<keyof ConnectionProfile["tokens"], SurfaceClient> {
  return {
    control: createSurfaceClient("control", profile.baseUrl, profile.tokens.control, fetcher),
    data: createSurfaceClient("data", profile.baseUrl, profile.tokens.data, fetcher),
    collection: createSurfaceClient("collection", profile.baseUrl, profile.tokens.collection, fetcher),
    admin: createSurfaceClient("admin", profile.baseUrl, profile.tokens.admin, fetcher)
  };
}

function createSurfaceClient(
  surface: SurfaceClient["surface"],
  baseUrl: string,
  token: string,
  fetcher?: typeof fetch
): SurfaceClient {
  const request = createHttpClient({
    baseUrl,
    token,
    fetcher
  });

  return {
    surface,
    get: <T,>(path: string) => request<T>({ path, method: "GET" }),
    post: <T,>(path: string, body: unknown) => request<T>({ path, method: "POST", body })
  };
}