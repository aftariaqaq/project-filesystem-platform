import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { OperationsPage } from "./OperationsPage";
import { renderWithProviders } from "../../test/renderWithProviders";

beforeEach(() => {
  vi.restoreAllMocks();
});

test("runs lock, skill, job, and exception acl workflows", async () => {
  const user = userEvent.setup();
  const requests: string[] = [];

  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      requests.push(url);

      if (url.endsWith("/projects/demo-project/locks")) {
        return jsonResponse({
          lock_id: "lk-123",
          path: "/workspace/survey/report.json",
          token: "tok-123",
          expires_at: "2026-04-02T12:00:00Z"
        }, 201);
      }

      if (url.endsWith("/projects/demo-project/locks/lk-123/renew")) {
        return jsonResponse({ renewed: true });
      }

      if (url.endsWith("/projects/demo-project/locks/lk-123/release")) {
        return jsonResponse({ released: true });
      }

      if (url.endsWith("/projects/demo-project/skills/submissions")) {
        return jsonResponse({
          submission_id: "subm-123",
          accepted: true
        }, 201);
      }

      if (url.endsWith("/jobs/job-123")) {
        return jsonResponse({
          job_id: "job-123",
          status: "done",
          job_type: "workspace_commit_logged"
        });
      }

      if (url.endsWith("/admin/projects/demo-project/exception-acls")) {
        return jsonResponse({
          exception_acl_id: "eacl-123"
        }, 201);
      }

      return jsonResponse({ message: "unexpected request" }, 404);
    })
  );

  renderWithProviders(<OperationsPage />, {
    activeProjectId: "demo-project",
    selectedPath: "/workspace/survey/report.json"
  });

  await user.click(screen.getByRole("button", { name: /获取锁/i }));
  await waitFor(() =>
    expect(screen.getByText(/已获取锁：lk-123/i)).toBeInTheDocument()
  );

  await user.click(screen.getByRole("button", { name: /续租锁/i }));
  await waitFor(() =>
    expect(screen.getByText(/锁已续租/i)).toBeInTheDocument()
  );

  await user.click(screen.getByRole("button", { name: /释放锁/i }));
  await waitFor(() =>
    expect(screen.getByText(/锁已释放/i)).toBeInTheDocument()
  );

  await user.click(screen.getByRole("button", { name: /提交技能/i }));
  await waitFor(() =>
    expect(screen.getByText(/提交记录：subm-123/i)).toBeInTheDocument()
  );

  await user.clear(screen.getByLabelText(/任务 id/i));
  await user.type(screen.getByLabelText(/任务 id/i), "job-123");
  await user.click(screen.getByRole("button", { name: /查询任务/i }));
  await waitFor(() =>
    expect(screen.getByText(/任务状态：done/i)).toBeInTheDocument()
  );

  await user.click(screen.getByRole("button", { name: /创建例外 acl/i }));
  await waitFor(() =>
    expect(screen.getByText(/例外 acl：eacl-123/i)).toBeInTheDocument()
  );

  expect(requests).toHaveLength(6);
});

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "Content-Type": "application/json"
    }
  });
}