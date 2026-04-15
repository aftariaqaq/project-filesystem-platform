import axios, { AxiosHeaders } from "axios";
import { notification } from "antd";
import { useConfigStore } from "@/store/useConfigStore";
import { parseApiError } from "@/utils/error";
import type { ApiSurface } from "@/types";

export const apiClient = axios.create({
  timeout: 30000
});

function getTokenBySurface(surface: ApiSurface): string {
  const state = useConfigStore.getState();
  switch (surface) {
    case "control":
      return state.controlToken;
    case "data":
      return state.dataToken;
    case "collection":
      return state.collectionToken;
    case "admin":
      return state.adminToken;
    default:
      return "";
  }
}

apiClient.interceptors.request.use((config) => {
  const state = useConfigStore.getState();
  config.baseURL = state.apiBaseUrl || "/api";

  const headers = AxiosHeaders.from(config.headers);
  const surface = (headers.get("X-API-Surface") as ApiSurface | undefined) || "none";
  const token = getTokenBySurface(surface);

  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  if (surface && surface !== "none") {
    headers.set("X-Request-Surface", surface);
  }
  headers.delete("X-API-Surface");
  config.headers = headers;

  return config;
});

apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    const headers = AxiosHeaders.from(error.config?.headers);
    const surface = (headers.get("X-Request-Surface") as ApiSurface | undefined) || "none";
    const parsed = parseApiError(error, surface);

    notification.error({
      message: parsed.title,
      description: parsed.message,
      placement: "bottomRight",
      duration: 4
    });

    return Promise.reject(error);
  }
);