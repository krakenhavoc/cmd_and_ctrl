import { defineConfig, devices } from "@playwright/test";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { CLIENT_ORIGIN, CLIENT_PORT, SERVER_ORIGIN, SERVER_PORT } from "./tests/env";

// Resolve repo-root-relative paths from this config file's location.
// The tests-e2e package lives one level below the repo root; the
// webServer commands run the Go server and Vite client from their
// own subdirectories.
const here = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(here, "..");

// Admin token matches `server/Makefile`'s `dev` default so the test
// stack reuses whatever already-running `make server-dev` instance is
// on :8080. Tests import this from ./tests/env.ts too.
//
// The ports come from CMDCTRL_DEV_SERVER_PORT / CMDCTRL_DEV_CLIENT_PORT
// (./tests/env.ts), defaulting to 8080 and 5173. The nightly's shards
// each set their own pair (#2661).
export const ADMIN_TOKEN = "dev-admin-token-not-for-production";

// Data dir mirrors `make server-dev` so the Scryfall index at
// <repo>/data/scryfall/default-cards.json is loaded — deck imports
// depend on it. If the server is already running (reuseExistingServer
// below), this block has no effect; when Playwright spawns its own
// server it points at the same shared dir the dev loop uses.
const serverDataDir = path.join(repoRoot, "data");

// CMDCTRL_E2E_SERVER_BIN, when set, is a server binary built beforehand,
// and the suite runs it instead of `go run ./cmd/server`. The nightly
// builds it in its own step (#3615): under `go run` the compile counted
// against the webServer timeout below, and on a hosted runner whose Go
// build cache is weeks stale it took ~100 s of the 120, so shards 1 and
// 4 timed out before a test ran on most nights. A built binary is up in
// about five seconds (the Scryfall index load).
const serverBin = process.env.CMDCTRL_E2E_SERVER_BIN;

export default defineConfig({
  testDir: "./tests",
  fullyParallel: false,
  // Lobby state is global per-process on the server; running tests in
  // parallel would have them race on game IDs and invite tokens. Keep
  // a single worker until we add per-test isolation on the server.
  workers: 1,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [["list"], ["html", { open: "never" }]] : "list",
  timeout: 30_000,
  // 10s: three browser contexts, two dev servers and the other E2E
  // runs share one runner. (This used to be blamed on the s19 helpers
  // seeding hands by pumping draw_card, which left pages re-rendering
  // 90-card hands; they move the card straight out of the library now,
  // #2253.)
  expect: { timeout: 10_000 },
  use: {
    baseURL: CLIENT_ORIGIN,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    video: "retain-on-failure",
  },
  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
    },
  ],
  webServer: [
    {
      // Run the Go server directly with `go run` so we don't depend on
      // a prebuilt binary. The env block pins a known admin token and
      // points CMDCTRL_DATA_DIR at the shared dev `<repo>/data` dir
      // (same as `make server-dev`) so the Scryfall index is available;
      // e2e leftovers land in data/games and data/replays.
      command: serverBin ? JSON.stringify(path.resolve(serverBin)) : "go run ./cmd/server",
      cwd: path.join(repoRoot, "server"),
      url: `${SERVER_ORIGIN}/healthz`,
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
      stdout: "pipe",
      stderr: "pipe",
      env: {
        CMDCTRL_ADMIN_TOKEN: ADMIN_TOKEN,
        CMDCTRL_DATA_DIR: serverDataDir,
        CMDCTRL_ADDR: `:${SERVER_PORT}`,
        // Lift the lobby join/login rate limits so serial suites that
        // mint many sessions (S19 spins up a fresh 2-player game per
        // test) don't have to sleep between tests. Dev/test only.
        CMDCTRL_DEV_RELAX_RATE_LIMITS: "1",
        // No table-load cap (ADR 0148). A shard runs every spec against
        // one server and no spec ends its tables, so they add up: the
        // prod default of 180 refused shard 1's 59th table with
        // `server_full` on the night of 2026-12-28 (#9962). The cap's
        // own tests are Go tests in internal/capacity and internal/lobby.
        CMDCTRL_MAX_TABLE_LOAD: "0",
      },
    },
    {
      // Vite dev server; proxies /ws, /admin, /games, /cards, /me,
      // /healthz to the Go server (see client/vite.config.ts, which
      // reads the same two port variables from the environment this
      // process inherits).
      command: `npm run dev -- --strictPort --port ${CLIENT_PORT}`,
      cwd: path.join(repoRoot, "client"),
      url: CLIENT_ORIGIN,
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
      stdout: "pipe",
      stderr: "pipe",
    },
  ],
});
