import test from "node:test";
import assert from "node:assert/strict";
import { mkdtemp, writeFile, rm } from "node:fs/promises";
import { createServer as createHttpServer } from "node:http";
import { tmpdir } from "node:os";
import path from "node:path";

import { createPortableServer } from "./portable-server.mjs";

test("portable server serves SPA assets and proxies api requests", async (t) => {
  const staticDir = await mkdtemp(path.join(tmpdir(), "portable-static-"));
  await writeFile(path.join(staticDir, "index.html"), "<html><body>portal shell</body></html>");
  await writeFile(path.join(staticDir, "asset.txt"), "asset-ok");

  const upstream = createHttpServer((req, res) => {
    if (req.url === "/healthz") {
      res.writeHead(200, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ status: "ok" }));
      return;
    }

    res.writeHead(404, { "Content-Type": "application/json" });
    res.end(JSON.stringify({ message: "missing" }));
  });

  await new Promise((resolve) => upstream.listen(0, "127.0.0.1", resolve));
  const upstreamPort = upstream.address().port;

  const portable = createPortableServer({
    staticDir,
    backendBaseUrl: `http://127.0.0.1:${upstreamPort}`,
    host: "127.0.0.1",
    port: 0
  });

  const running = await portable.start();

  t.after(async () => {
    await portable.stop();
    await new Promise((resolve) => upstream.close(resolve));
    await rm(staticDir, { recursive: true, force: true });
  });

  const staticResponse = await fetch(`http://127.0.0.1:${running.port}/asset.txt`);
  assert.equal(await staticResponse.text(), "asset-ok");

  const spaResponse = await fetch(`http://127.0.0.1:${running.port}/app/workspace`);
  assert.match(await spaResponse.text(), /portal shell/);

  const apiResponse = await fetch(`http://127.0.0.1:${running.port}/api/healthz`);
  assert.deepEqual(await apiResponse.json(), { status: "ok" });
});