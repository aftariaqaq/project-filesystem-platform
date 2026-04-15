import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { WorkspacePage } from "./WorkspacePage";
import { renderWithProviders } from "../../test/renderWithProviders";

beforeEach(() => {
  vi.restoreAllMocks();
});

test("renders the workspace tree, shows metadata, and loads file history", async () => {
  const user = userEvent.setup();
  const requests: string[] = [];

  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      requests.push(url);

      if (url.includes("/files/tree")) {
        return jsonResponse({
          path: "/workspace",
          entry_type: "directory",
          snapshot_id: "snap-001",
          children: [
            {
              path: "/workspace/survey",
              entry_type: "directory",
              snapshot_id: "snap-001",
              children: [
                {
                  path: "/workspace/survey/report.json",
                  entry_type: "file",
                  logical_file_id: "lf-001",
                  file_version_id: "fv-002",
                  content_ref: "s3://platform-content/demo/report.json",
                  snapshot_id: "snap-001"
                }
              ]
            }
          ]
        });
      }

      if (url.includes("/files/by-path")) {
        return jsonResponse({
          path: "/workspace/survey/report.json",
          logical_file_id: "lf-001",
          file_version_id: "fv-002",
          content_ref: "s3://platform-content/demo/report.json",
          snapshot_id: "snap-001"
        });
      }

      if (url.includes("/files/history")) {
        return jsonResponse([
          {
            path: "/workspace/survey/report.json",
            logical_file_id: "lf-001",
            file_version_id: "fv-002",
            content_ref: "s3://platform-content/demo/report.json",
            snapshot_id: ""
          },
          {
            path: "/workspace/survey/report.json",
            logical_file_id: "lf-001",
            file_version_id: "fv-001",
            content_ref: "s3://platform-content/demo/report-v1.json",
            snapshot_id: ""
          }
        ]);
      }

      return jsonResponse({ message: "unexpected request" }, 404);
    })
  );

  const setSelectedPath = vi.fn();

  renderWithProviders(<WorkspacePage />, {
    activeProjectId: "demo-project",
    selectedPath: "/workspace",
    setSelectedPath
  });

  await waitFor(() =>
    expect(screen.getByRole("button", { name: /report\.json/i })).toBeInTheDocument()
  );
  expect(screen.getByText(/当前节点/i)).toBeInTheDocument();
  expect(screen.getByText("/workspace")).toBeInTheDocument();

  await user.click(screen.getByRole("button", { name: /report\.json/i }));

  await waitFor(() =>
    expect(
      screen.getAllByText(/s3:\/\/platform-content\/demo\/report\.json/i).length
    ).toBeGreaterThanOrEqual(1)
  );
  await waitFor(() =>
    expect(screen.getByText(/fv-001/i)).toBeInTheDocument()
  );

  expect(setSelectedPath).toHaveBeenCalledWith("/workspace/survey/report.json");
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