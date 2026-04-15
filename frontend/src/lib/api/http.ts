import type { ApiRequestOptions } from "./types";

interface HttpClientConfig {
  baseUrl: string;
  token: string;
  fetcher?: typeof fetch;
}

export function createHttpClient(config: HttpClientConfig) {
  const fetcher = config.fetcher ?? fetch;
  const baseUrl = config.baseUrl.replace(/\/+$/, "");

  return async function request<T>({ path, method = "GET", body }: ApiRequestOptions): Promise<T> {
    const headers: Record<string, string> = {};
    if (config.token) {
      headers.Authorization = `Bearer ${config.token}`;
    }
    if (body !== undefined) {
      headers["Content-Type"] = "application/json";
    }

    const response = await fetcher(`${baseUrl}${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body)
    });

    const isJSON = response.headers.get("Content-Type")?.includes("application/json");
    const payload = isJSON ? await response.json() : await response.text();

    if (!response.ok) {
      throw new Error(typeof payload === "string" ? payload : JSON.stringify(payload));
    }

    return payload as T;
  };
}