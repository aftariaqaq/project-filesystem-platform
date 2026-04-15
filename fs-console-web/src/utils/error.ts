import { AxiosError } from "axios";
import type { ApiErrorEnvelope, ApiSurface } from "@/types";

export interface ParsedError {
  title: string;
  message: string;
  surface?: ApiSurface;
  rawDetails?: unknown;
}

export function parseApiError(error: unknown, surface?: ApiSurface): ParsedError {
  if (!(error instanceof AxiosError)) {
    return {
      title: "未知错误",
      message: String(error)
    };
  }

  if (!error.response) {
    return {
      title: "网络错误",
      message: "服务不可达，请检查 API 基础地址或后端服务状态。",
      surface,
      rawDetails: error.message
    };
  }

  const status = error.response.status;
  const data = error.response.data as ApiErrorEnvelope | undefined;
  const message = data?.error?.message || data?.message || error.message;

  if (status === 401 || status === 403) {
    return {
      title: "鉴权失败",
      message: `${String(surface || "unknown").toUpperCase()} 令牌无效或缺失。`,
      surface,
      rawDetails: data
    };
  }

  if (status === 409) {
    return {
      title: "检测到冲突",
      message: `基础快照：${data?.base_snapshot_id || "unknown"}，当前快照：${data?.current_snapshot_id || "unknown"}。`,
      surface,
      rawDetails: data
    };
  }

  if (data?.error?.code === "lock_required") {
    return {
      title: "需要文件锁",
      message,
      surface,
      rawDetails: data
    };
  }

  return {
    title: `请求失败 (${status})`,
    message,
    surface,
    rawDetails: data
  };
}