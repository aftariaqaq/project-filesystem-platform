import { normalizeError } from "./normalizeError";

test("identifies unauthorized responses by surface", () => {
  const error = new Error(
    JSON.stringify({
      status: "error",
      error: {
        code: "unauthorized",
        message: "missing or invalid token"
      }
    })
  );

  expect(normalizeError("data", error)).toEqual({
    kind: "unauthorized",
    surface: "data",
    code: "unauthorized",
    message: "data token 无效：missing or invalid token"
  });
});

test("extracts both snapshot ids from conflict responses", () => {
  const error = new Error(
    JSON.stringify({
      status: "conflict",
      base_snapshot_id: "snap-001",
      current_snapshot_id: "snap-999",
      message: "conflict detected; commit rejected"
    })
  );

  expect(normalizeError("data", error)).toEqual({
    kind: "conflict",
    surface: "data",
    message: "冲突：conflict detected; commit rejected",
    baseSnapshotId: "snap-001",
    currentSnapshotId: "snap-999"
  });
});

test("extracts the locked path from lock-required responses", () => {
  const error = new Error(
    JSON.stringify({
      status: "error",
      error: {
        code: "lock_required",
        message: "lock required for path /workspace/survey/report.json"
      }
    })
  );

  expect(normalizeError("data", error)).toEqual({
    kind: "lock_required",
    surface: "data",
    code: "lock_required",
    message: "路径需要锁：/workspace/survey/report.json",
    path: "/workspace/survey/report.json"
  });
});