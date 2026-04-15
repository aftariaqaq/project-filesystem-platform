export interface NormalizedError {
  kind: "unauthorized" | "conflict" | "lock_required" | "unknown";
  surface: string;
  message: string;
  code?: string;
  currentSnapshotId?: string;
  baseSnapshotId?: string;
  path?: string;
}

export function normalizeError(surface: string, error: unknown): NormalizedError {
  const rawMessage =
    error instanceof Error ? error.message : "请求失败";

  try {
    const payload = JSON.parse(rawMessage) as {
      status?: string;
      message?: string;
      base_snapshot_id?: string;
      current_snapshot_id?: string;
      error?: {
        code?: string;
        message?: string;
      };
    };

    if (payload.error?.code === "unauthorized") {
      return {
        kind: "unauthorized",
        surface,
        code: payload.error.code,
        message: `${surface} token 无效：${payload.error.message}`
      };
    }

    if (payload.status === "conflict") {
      return {
        kind: "conflict",
        surface,
        message: payload.message ? `冲突：${payload.message}` : "检测到冲突",
        baseSnapshotId: payload.base_snapshot_id,
        currentSnapshotId: payload.current_snapshot_id
      };
    }

    if (payload.error?.code === "lock_required") {
      const path = (payload.error.message ?? "").replace(/^lock required for path\s+/i, "");
      const message = path ? `路径需要锁：${path}` : "路径需要锁";
      return {
        kind: "lock_required",
        surface,
        code: payload.error.code,
        message,
        path
      };
    }

    if (payload.error?.message) {
      return {
        kind: "unknown",
        surface,
        code: payload.error.code,
        message: payload.error.message
      };
    }
  } catch {
    return {
      kind: "unknown",
      surface,
      message: rawMessage
    };
  }

  return {
    kind: "unknown",
    surface,
    message: rawMessage
  };
}