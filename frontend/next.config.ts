import type { NextConfig } from "next";

// The Go server serves the static export in production and proxies to `next dev` in development, so the pages
// never need a Node server.
const config: NextConfig = {
  output: "export",
  // The browser tests use their own build folder, so they can run while a developer's next dev is open.
  distDir: process.env.NEXT_DIST_DIR ?? ".next",
  // Phones on the local network load the dev server through the Go server's address.
  allowedDevOrigins: ["*.local", "192.168.*.*", "10.*.*.*"],
  // next dev writes an AGENTS.md when an AI agent runs it; the repository keeps its own instructions in CLAUDE.md.
  agentRules: false,
};

export default config;
