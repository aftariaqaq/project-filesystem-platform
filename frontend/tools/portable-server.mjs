import { createServer as createHttpServer } from "node:http";
import { readFile, stat } from "node:fs/promises";
import path from "node:path";

const textContentTypes = new Map([
  [".html", "text/html; charset=utf-8"],
  [".js", "application/javascript; charset=utf-8"],
  [".css", "text/css; charset=utf-8"],
  [".json", "application/json; charset=utf-8"],
  [".txt", "text/plain; charset=utf-8"],
  [".svg", "image/svg+xml"]
]);

export function createPortableServer({
  staticDir,
  backendBaseUrl,
  host = "127.0.0.1",
  port = 9430
}) {
  const normalizedStaticDir = path.resolve(staticDir);
  const normalizedBackendBaseUrl = backendBaseUrl.replace(/\/+$/, "");

  const server = createHttpServer(async (req, res) => {
    try {
      const method = req.method ?? "GET";
      const requestPath = new URL(req.url ?? "/", "http://localhost").pathname;

      if (requestPath.startsWith("/api/")) {
        await proxyRequest(req, res, normalizedBackendBaseUrl, requestPath, method);
        return;
      }

      await serveStatic(res, normalizedStaticDir, requestPath);
    } catch (error) {
      res.writeHead(500, { "Content-Type": "application/json; charset=utf-8" });
      res.end(
        JSON.stringify({
          status: "error",
          error: {
            code: "portable_server_error",
            message: error instanceof Error ? error.message : "unexpected server error"
          }
        })
      );
    }
  });

  return {
    server,
    async start() {
      await new Promise((resolve, reject) => {
        server.once("error", reject);
        server.listen(port, host, () => {
          server.off("error", reject);
          resolve();
        });
      });

      const address = server.address();
      if (!address || typeof address === "string") {
        throw new Error("portable server failed to resolve address");
      }

      return {
        host,
        port: address.port
      };
    },
    async stop() {
      if (!server.listening) {
        return;
      }

      await new Promise((resolve, reject) => {
        server.close((error) => {
          if (error) {
            reject(error);
            return;
          }
          resolve();
        });
      });
    }
  };
}

async function proxyRequest(req, res, backendBaseUrl, requestPath, method) {
  const body = await readRequestBody(req);
  const upstreamUrl = `${backendBaseUrl}${requestPath.slice(4)}${new URL(req.url ?? "/", "http://localhost").search}`;
  const headers = new Headers();

  for (const [key, value] of Object.entries(req.headers)) {
    if (!value || key.toLowerCase() === "host" || key.toLowerCase() === "content-length") {
      continue;
    }
    if (Array.isArray(value)) {
      headers.set(key, value.join(", "));
      continue;
    }
    headers.set(key, value);
  }

  const upstream = await fetch(upstreamUrl, {
    method,
    headers,
    body: body.length > 0 && method !== "GET" && method !== "HEAD" ? body : undefined
  });

  const responseBuffer = Buffer.from(await upstream.arrayBuffer());
  const responseHeaders = {};
  upstream.headers.forEach((value, key) => {
    if (key.toLowerCase() === "content-length") {
      return;
    }
    responseHeaders[key] = value;
  });

  res.writeHead(upstream.status, responseHeaders);
  res.end(responseBuffer);
}

async function serveStatic(res, staticDir, requestPath) {
  const cleanPath = requestPath === "/" ? "/index.html" : requestPath;
  const candidate = path.resolve(staticDir, `.${cleanPath}`);

  if (candidate.startsWith(staticDir) && (await fileExists(candidate))) {
    const file = await readFile(candidate);
    res.writeHead(200, {
      "Content-Type": contentTypeFor(candidate),
      "Cache-Control": requestPath === "/" ? "no-cache" : "public, max-age=300"
    });
    res.end(file);
    return;
  }

  const indexPath = path.join(staticDir, "index.html");
  const index = await readFile(indexPath);
  res.writeHead(200, {
    "Content-Type": "text/html; charset=utf-8",
    "Cache-Control": "no-cache"
  });
  res.end(index);
}

async function readRequestBody(req) {
  const chunks = [];
  for await (const chunk of req) {
    chunks.push(chunk);
  }
  return Buffer.concat(chunks);
}

async function fileExists(target) {
  try {
    const details = await stat(target);
    return details.isFile();
  } catch {
    return false;
  }
}

function contentTypeFor(filename) {
  return textContentTypes.get(path.extname(filename).toLowerCase()) ?? "application/octet-stream";
}