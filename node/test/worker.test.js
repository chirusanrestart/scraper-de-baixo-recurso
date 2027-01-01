import test from "node:test";
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { fileURLToPath } from "node:url";
import { dirname, resolve } from "node:path";

const here = dirname(fileURLToPath(import.meta.url));
const worker = resolve(here, "../src/worker.js");

test("worker parses HTML and returns normalized media URLs", async () => {
  const child = spawn(process.execPath, [worker], { stdio: ["pipe", "pipe", "pipe"] });
  const input = JSON.stringify({ id: "test-1", op: "parse-html", url: "https://example.com/", html: "<html><head><title>Teste</title></head><body><img src=\"/a.jpg\"><video src=\"/v.mp4\"></video></body></html>" }) + "\n";
  child.stdin.end(input);
  let stdout = "";
  child.stdout.setEncoding("utf8");
  child.stdout.on("data", chunk => { stdout += chunk; });
  const [code] = await once(child, "close");
  assert.equal(code, 0);
  const response = JSON.parse(stdout.trim());
  assert.equal(response.id, "test-1");
  assert.equal(response.ok, true);
  assert.equal(response.result.title, "Teste");
  assert.deepEqual(response.result.images, ["https://example.com/a.jpg"]);
  assert.deepEqual(response.result.media, ["https://example.com/v.mp4"]);
});

test("worker returns a structured error for unknown operations", async () => {
  const child = spawn(process.execPath, [worker], { stdio: ["pipe", "pipe", "pipe"] });
  child.stdin.end(JSON.stringify({ id: "test-2", op: "not-real" }) + "\n");
  let stdout = "";
  child.stdout.setEncoding("utf8");
  child.stdout.on("data", chunk => { stdout += chunk; });
  const [code] = await once(child, "close");
  assert.equal(code, 0);
  const response = JSON.parse(stdout.trim());
  assert.equal(response.ok, false);
  assert.match(response.error, /operação desconhecida/);
});
