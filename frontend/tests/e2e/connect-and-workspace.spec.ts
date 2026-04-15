import { expect, test } from "@playwright/test";

test("connects, creates a project, initializes a template, and inspects workspace metadata", async ({
  page
}) => {
  await page.addInitScript(() => {
    window.localStorage.clear();
  });

  await page.route(/\/api\/(projects|jobs)(\/|$)/, async (route) => {
    const request = route.request();
    const url = request.url();
    const method = request.method();

    if (method === "POST" && url.endsWith("/api/projects")) {
      await route.fulfill(jsonResponse({
        project_id: "demo-project",
        name: "demo-project"
      }, 201));
      return;
    }

    if (method === "POST" && url.includes("/api/projects/demo-project/workspace-template:init")) {
      await route.fulfill(jsonResponse({
        template_id: "tpl-123",
        snapshot_id: "snap-001",
        policy_version_id: "pv-001"
      }, 201));
      return;
    }

    if (method === "GET" && url.includes("/api/projects/demo-project/files/tree")) {
      await route.fulfill(jsonResponse({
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
                file_version_id: "fv-001",
                content_ref: "obj-001",
                snapshot_id: "snap-001"
              }
            ]
          }
        ]
      }));
      return;
    }

    if (method === "GET" && url.includes("/api/projects/demo-project/files/by-path")) {
      await route.fulfill(jsonResponse({
        path: "/workspace/survey/report.json",
        logical_file_id: "lf-001",
        file_version_id: "fv-001",
        content_ref: "obj-001",
        snapshot_id: "snap-001"
      }));
      return;
    }

    if (method === "GET" && url.includes("/api/projects/demo-project/files/history")) {
      await route.fulfill(jsonResponse([
        {
          path: "/workspace/survey/report.json",
          logical_file_id: "lf-001",
          file_version_id: "fv-001",
          content_ref: "obj-001",
          snapshot_id: ""
        }
      ]));
      return;
    }

    await route.fulfill(jsonResponse({ message: `Unhandled route: ${method} ${url}` }, 404));
  });

  await page.goto("/connect", { waitUntil: "networkidle" });
  await page.locator("#connect-base-url").fill("/api");
  await page.locator("#connect-control-token").fill("control-token");
  await page.locator("#connect-data-token").fill("data-token");
  await page.locator("#connect-collection-token").fill("collection-token");
  await page.locator("#connect-admin-token").fill("admin-token");
  await page.getByRole("button", { name: "保存连接" }).click();

  await page.waitForURL("**/app/overview");
  await expect(page.getByText("平台端点已就绪")).toBeVisible();

  await page.getByRole("link", { name: "项目" }).click();
  await page.locator("#project-id-input").fill("demo-project");
  await page.locator("#project-name-input").fill("demo-project");
  await page.getByRole("button", { name: "创建项目" }).click();
  await expect(page.getByText("项目已创建：demo-project")).toBeVisible();
  await page.getByRole("button", { name: "初始化模板" }).click();
  await expect(page.getByText(/模板已初始化，snapshot：snap-001/i)).toBeVisible();

  await page.getByRole("link", { name: "工作区" }).click();
  await expect(page.getByRole("button", { name: /report\.json/i })).toBeVisible();
  await page.getByRole("button", { name: /report\.json/i }).click();
  await expect(page.getByRole("heading", { name: "/workspace/survey/report.json" })).toBeVisible();
  await expect(page.getByText("lf-001")).toBeVisible();
  await expect(page.getByText("obj-001").first()).toBeVisible();
});

function jsonResponse(body: unknown, status = 200) {
  return {
    status,
    contentType: "application/json",
    body: JSON.stringify(body)
  };
}