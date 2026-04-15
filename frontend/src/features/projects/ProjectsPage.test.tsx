import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ProjectsPage } from "./ProjectsPage";
import { renderWithProviders } from "../../test/renderWithProviders";

beforeEach(() => {
  vi.restoreAllMocks();
});

test("creates a project, initializes a template, and fetches the current policy version", async () => {
  const user = userEvent.setup();
  const requests: Array<{ input: RequestInfo | URL; init?: RequestInit }> = [];

  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      requests.push({ input, init });
      const url = String(input);

      if (url.endsWith("/projects")) {
        return jsonResponse({ project_id: "demo-project", name: "demo-project" });
      }

      if (url.includes("/workspace-template:init")) {
        return jsonResponse({
          template_id: "tpl-123",
          snapshot_id: "snap-123",
          policy_version_id: "pv-123"
        });
      }

      if (url.includes("/policy-version/current")) {
        return jsonResponse({
          project_id: "demo-project",
          policy_version_id: "pv-123",
          status: "effective"
        });
      }

      return jsonResponse({ message: "unexpected request" }, 404);
    })
  );

  const setActiveProjectId = vi.fn();
  const registerProject = vi.fn();

  renderWithProviders(<ProjectsPage />, {
    setActiveProjectId,
    registerProject
  });

  await user.type(screen.getByLabelText(/项目 id/i), "demo-project");
  await user.type(screen.getByLabelText(/名称/i), "demo-project");
  await user.click(screen.getByRole("button", { name: /创建项目/i }));

  await waitFor(() =>
    expect(screen.getByText(/项目已创建：demo-project/i)).toBeInTheDocument()
  );

  await user.click(screen.getByRole("button", { name: /初始化模板/i }));
  await waitFor(() =>
    expect(screen.getByText(/模板已初始化，snapshot：snap-123/i)).toBeInTheDocument()
  );

  await user.click(screen.getByRole("button", { name: /刷新策略版本/i }));
  await waitFor(() =>
    expect(screen.getByText(/策略版本：pv-123/i)).toBeInTheDocument()
  );

  expect(setActiveProjectId).toHaveBeenCalledWith("demo-project");
  expect(registerProject).toHaveBeenCalledWith("demo-project");
  expect(requests).toHaveLength(3);
});

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "Content-Type": "application/json"
    }
  });
}