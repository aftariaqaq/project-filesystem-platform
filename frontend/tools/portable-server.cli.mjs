import { readFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { createPortableServer } from "./portable-server.mjs";

const currentDir = path.dirname(fileURLToPath(import.meta.url));
const configPath = process.argv[2]
  ? path.resolve(process.argv[2])
  : path.resolve(currentDir, "../portable/config/portable-config.json");

const raw = await readFile(configPath, "utf8");
const config = JSON.parse(raw);

const server = createPortableServer({
  staticDir: path.resolve(path.dirname(configPath), config.staticDir),
  backendBaseUrl: config.backendBaseUrl,
  host: config.listenHost,
  port: config.listenPort
});

const running = await server.start();
console.log(
  `Portable frontend server listening on http://${running.host}:${running.port} -> ${config.backendBaseUrl}`
);

process.on("SIGINT", async () => {
  await server.stop();
  process.exit(0);
});

process.on("SIGTERM", async () => {
  await server.stop();
  process.exit(0);
});