import { spawn } from "node:child_process";
import { existsSync } from "node:fs";

const defaultBin = "/opt/homebrew/bin/totonoi";

export function resolveTotonoiPath(configured: string | undefined): string {
  const trimmed = (configured ?? "").trim();
  if (trimmed && existsSync(trimmed)) {
    return trimmed;
  }
  if (existsSync(defaultBin)) {
    return defaultBin;
  }
  return trimmed || defaultBin;
}

export function runTotonoi(bin: string, text: string, extraArgs: string[] = []): Promise<string> {
  return new Promise((resolve, reject) => {
    const child = spawn(bin, extraArgs, { stdio: ["pipe", "pipe", "pipe"] });
    let stdout = "";
    let stderr = "";
    child.stdout.setEncoding("utf8");
    child.stderr.setEncoding("utf8");
    child.stdout.on("data", (chunk: string) => {
      stdout += chunk;
    });
    child.stderr.on("data", (chunk: string) => {
      stderr += chunk;
    });
    child.on("error", (err) => {
      reject(err);
    });
    child.on("close", (code) => {
      if (code === 0) {
        resolve(stdout.replace(/\n$/, ""));
        return;
      }
      const detail = stderr.trim() || stdout.trim() || `totonoi exited with code ${code}`;
      reject(new Error(detail));
    });
    child.stdin.end(text, "utf8");
  });
}

export function formatArgs(format: string | undefined): string[] {
  const value = (format ?? "plain").trim();
  if (!value || value === "plain") {
    return [];
  }
  return ["--format", value];
}
