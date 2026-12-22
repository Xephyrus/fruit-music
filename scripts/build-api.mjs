#!/usr/bin/env node
/**
 * Release/dev build for the Go API with stripped symbols (-s -w).
 */
import { spawnSync } from "node:child_process";
import { existsSync, mkdirSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const apiDir = resolve(dirname(fileURLToPath(import.meta.url)), "../services/api");
const binDir = join(apiDir, "bin");
const outName = process.platform === "win32" ? "server.exe" : "server";
const outPath = join(binDir, outName);

function goWorks(cmd) {
  // Avoid shell:true + args (Node DEP0190); resolve a real executable instead.
  const result = spawnSync(cmd, ["version"], {
    encoding: "utf8",
    windowsHide: true,
  });
  return result.status === 0 ? cmd : null;
}

function resolveGoExecutable() {
  const pathCandidates =
    process.platform === "win32" ? ["go.exe", "go"] : ["go"];
  for (const name of pathCandidates) {
    const fromPath = goWorks(name);
    if (fromPath) return fromPath;
  }
  const fallbacks =
    process.platform === "win32"
      ? [
          process.env.GOROOT ? join(process.env.GOROOT, "bin", "go.exe") : null,
          "C:\\Program Files\\Go\\bin\\go.exe",
        ].filter(Boolean)
      : [
          process.env.GOROOT ? join(process.env.GOROOT, "bin", "go") : null,
          "/usr/local/go/bin/go",
        ].filter(Boolean);
  for (const candidate of fallbacks) {
    if (!existsSync(candidate)) continue;
    if (goWorks(candidate)) return candidate;
  }
  console.error("Go not found on PATH (or GOROOT).");
  process.exit(1);
}

const env = { ...process.env };
if (!env.GOPROXY) env.GOPROXY = "https://goproxy.cn,direct";

const go = resolveGoExecutable();
mkdirSync(binDir, { recursive: true });

const args = ["build", "-trimpath", "-ldflags", "-s -w", "-o", outPath, "./cmd/server"];
console.log(`[build-api] ${go} ${args.join(" ")}`);
const build = spawnSync(go, args, {
  cwd: apiDir,
  env,
  stdio: "inherit",
  windowsHide: true,
});
process.exit(build.status ?? 1);
