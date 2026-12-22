#!/usr/bin/env node
/**
 * Stable API dev runner:
 * - Resolves Go from PATH or GOROOT
 * - Stops a previous bin/server(.exe) so rebuild + bind succeed
 * - Builds to services/api/bin/server(.exe) then runs it
 *   (avoids `go run` temp paths that retrigger Windows Firewall every time)
 * - Defaults HOST=127.0.0.1 so we only bind loopback
 */
import { spawn, spawnSync } from "node:child_process";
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
          process.env.GOROOT
            ? join(process.env.GOROOT, "bin", "go.exe")
            : null,
          "C:\\Program Files\\Go\\bin\\go.exe",
        ].filter(Boolean)
      : [
          process.env.GOROOT
            ? join(process.env.GOROOT, "bin", "go")
            : null,
          "/usr/local/go/bin/go",
        ].filter(Boolean);

  for (const candidate of fallbacks) {
    if (!existsSync(candidate)) continue;
    const ok = goWorks(candidate);
    if (ok) return ok;
  }

  console.error("Go not found. Install Go and ensure it is available on PATH (or set GOROOT).");
  process.exit(1);
}

/** Stop a leftover bin/server so Windows can overwrite the exe and free the listen port. */
function stopExistingServer() {
  if (!existsSync(outPath)) return;

  if (process.platform === "win32") {
    const ps = `
$target = [System.IO.Path]::GetFullPath('${outPath.replace(/'/g, "''")}')
Get-CimInstance Win32_Process -Filter "Name='${outName.replace(/'/g, "''")}'" -ErrorAction SilentlyContinue |
  Where-Object { $_.ExecutablePath -and ([System.IO.Path]::GetFullPath($_.ExecutablePath) -eq $target) } |
  ForEach-Object {
    Write-Host ("[dev-api] stopping previous server pid=" + $_.ProcessId)
    Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue
  }
`;
    spawnSync(
      "powershell.exe",
      ["-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps],
      { stdio: "inherit", windowsHide: true },
    );
    return;
  }

  const listed = spawnSync("pgrep", ["-f", outPath], { encoding: "utf8" });
  const pids = (listed.stdout || "")
    .split(/\s+/)
    .map((s) => s.trim())
    .filter(Boolean);
  for (const pid of pids) {
    console.log(`[dev-api] stopping previous server pid=${pid}`);
    try {
      process.kill(Number(pid), "SIGTERM");
    } catch {
      /* already gone */
    }
  }
}

const env = { ...process.env };
if (!env.GOPROXY) {
  env.GOPROXY = "https://goproxy.cn,direct";
}
// Loopback-only by default — reduces Windows Firewall prompts for LAN/public exposure.
if (!env.HOST) {
  env.HOST = "127.0.0.1";
}

const go = resolveGoExecutable();
mkdirSync(binDir, { recursive: true });
stopExistingServer();

console.log(`[dev-api] building ${outPath}`);
const build = spawnSync(go, ["build", "-trimpath", "-ldflags", "-s -w", "-o", outPath, "./cmd/server"], {
  cwd: apiDir,
  env,
  stdio: "inherit",
  windowsHide: true,
});
if (build.status !== 0) {
  process.exit(build.status ?? 1);
}

const child = spawn(outPath, [], {
  cwd: apiDir,
  env,
  stdio: "inherit",
  windowsHide: true,
});

child.on("exit", (code, signal) => {
  if (signal) {
    process.kill(process.pid, signal);
    return;
  }
  process.exit(code ?? 1);
});
