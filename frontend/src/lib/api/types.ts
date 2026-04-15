import type { Surface } from "../storage/connectionProfile";

export interface ApiRequestOptions {
  path: string;
  method?: "GET" | "POST";
  body?: unknown;
}

export interface SurfaceClient {
  surface: Surface;
  get<T>(path: string): Promise<T>;
  post<T>(path: string, body: unknown): Promise<T>;
}