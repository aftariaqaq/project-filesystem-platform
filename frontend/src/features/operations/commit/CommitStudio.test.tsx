import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { CommitStudio } from "./CommitStudio";
import { renderWithProviders } from "../../../test/renderWithProviders";

beforeEach(() => {
  vi.restoreAllMocks();
});

test("uploads a content object and assembles a commit request", async () => {
  const user = userEvent.setup();
  const requests: Array<{ input: RequestInfo | URL; init?: RequestInit }> = [];
  const onCommitted = vi.fn();

  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      requests.push({ input, init });
      const url = String(input);

      if (url.includes("/content-objects")) {
        return jsonResponse({
          content_ref: "obj-123",
          checksum: "sha256:abc",
          size: 18,
          content_type: "application/json",
          blob_path: "s3://platform-content/demo/report.json"
        }, 201);
      }

      if (url.includes("/commits")) {
        return jsonResponse({
          result_snapshot_id: "snap-002",
          change_set_id: "chg-002"
        }, 201);
      }

      return jsonResponse({ message: "unexpected request" }, 404);
    })
  );

  renderWithProviders(
    <CommitStudio
      currentSnapshotId="snap-001"
      selectedPath="/workspace/survey/report.json"
      baseFileVersionId="fv-001"
      onCommitted={onCommitted}
    />,
    {
      activeProjectId: "demo-project"
    }
  );

  fireEvent.change(screen.getByLabelText(/^内容$/i), {
    target: { value: '{"site":"A"}' }
  });
  await user.clear(screen.getByLabelText(/提交说明/i));
  await user.type(screen.getByLabelText(/提交说明/i), "update report");
  await user.clear(screen.getByLabelText(/提交用户/i));
  await user.type(screen.getByLabelText(/提交用户/i), "surveyor.zhang");
  await user.clear(screen.getByLabelText(/提交代理/i));
  await user.type(screen.getByLabelText(/提交代理/i), "surveyor.zhang.agent");
  await user.click(screen.getByRole("button", { name: /上传并提交/i }));

  await waitFor(() =>
    expect(screen.getByText(/提交已创建：snap-002/i)).toBeInTheDocument()
  );

  expect(requests).toHaveLength(2);
  expect(JSON.parse(String(requests[0].init?.body))).toEqual({
    content: '{"site":"A"}',
    content_type: "application/json"
  });
  expect(JSON.parse(String(requests[1].init?.body))).toEqual({
    base_snapshot_id: "snap-001",
    message: "update report",
    author_user: "surveyor.zhang",
    author_agent: "surveyor.zhang.agent",
    operations: [
      {
        op: "update_file",
        path: "/workspace/survey/report.json",
        content_ref: "obj-123",
        base_file_version_id: "fv-001",
        lock_token: ""
      }
    ]
  });
  expect(onCommitted).toHaveBeenCalledWith("snap-002");
});

test("renders the current snapshot when a stale commit conflicts", async () => {
  const user = userEvent.setup();

  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);

      if (url.includes("/content-objects")) {
        return jsonResponse({
          content_ref: "obj-123",
          checksum: "sha256:abc",
          size: 18,
          content_type: "application/json"
        }, 201);
      }

      if (url.includes("/commits")) {
        return jsonResponse({
          status: "conflict",
          project_id: "demo-project",
          base_snapshot_id: "snap-001",
          current_snapshot_id: "snap-999",
          message: "conflict detected; commit rejected"
        }, 409);
      }

      return jsonResponse({ message: "unexpected request" }, 404);
    })
  );

  renderWithProviders(
    <CommitStudio
      currentSnapshotId="snap-001"
      selectedPath="/workspace/survey/report.json"
      baseFileVersionId="fv-001"
    />,
    {
      activeProjectId: "demo-project"
    }
  );

  await user.click(screen.getByRole("button", { name: /上传并提交/i }));

  await waitFor(() =>
    expect(screen.getByText(/当前 snapshot：snap-999/i)).toBeInTheDocument()
  );
});

test("renders the lock-required error for required-lock paths", async () => {
  const user = userEvent.setup();

  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);

      if (url.includes("/content-objects")) {
        return jsonResponse({
          content_ref: "obj-123",
          checksum: "sha256:abc",
          size: 18,
          content_type: "application/json"
        }, 201);
      }

      if (url.includes("/commits")) {
        return jsonResponse({
          status: "error",
          error: {
            code: "lock_required",
            message: "lock required for path /workspace/survey/report.json"
          }
        }, 409);
      }

      return jsonResponse({ message: "unexpected request" }, 404);
    })
  );

  renderWithProviders(
    <CommitStudio
      currentSnapshotId="snap-001"
      selectedPath="/workspace/survey/report.json"
      baseFileVersionId="fv-001"
    />,
    {
      activeProjectId: "demo-project"
    }
  );

  await user.click(screen.getByRole("button", { name: /上传并提交/i }));

  await waitFor(() =>
    expect(
      screen.getByText(/路径需要锁：\/workspace\/survey\/report\.json/i)
    ).toBeInTheDocument()
  );
});

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "Content-Type": "application/json"
    }
  });
}