import { createSurfaceClients } from "./clients";
import type { ConnectionProfile } from "../storage/connectionProfile";

test("attaches the correct bearer token for each surface request", async () => {
  const requests: Array<{ input: RequestInfo | URL; init?: RequestInit }> = [];
  const fetcher: typeof fetch = async (input, init) => {
    requests.push({ input, init });
    return new Response(JSON.stringify({ ok: true }), {
      status: 200,
      headers: { "Content-Type": "application/json" }
    });
  };

  const profile: ConnectionProfile = {
    baseUrl: "http://127.0.0.1:9424",
    tokens: {
      control: "control-token",
      data: "data-token",
      collection: "collection-token",
      admin: "admin-token"
    }
  };

  const clients = createSurfaceClients(profile, fetcher);

  await clients.control.get("/projects/demo/policy-version/current");
  await clients.data.get("/projects/demo/files/tree?path=/workspace");
  await clients.collection.post("/projects/demo/skills/submissions", { manifest_version: 1 });
  await clients.admin.get("/jobs/job-123");

  const authHeaders = requests.map((request) => request.init?.headers as HeadersInit);
  const values = authHeaders.map((headers) =>
    headers instanceof Headers ? headers.get("Authorization") : (headers as Record<string, string>).Authorization
  );

  expect(values).toEqual([
    "Bearer control-token",
    "Bearer data-token",
    "Bearer collection-token",
    "Bearer admin-token"
  ]);
});