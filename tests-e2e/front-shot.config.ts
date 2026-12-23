import { defineConfig } from "@playwright/test";
import base from "./playwright.config";

// Retakes the front page's picture of the table (tests/ never runs it).
// See front-shot/table.shot.ts.
export default defineConfig({
  ...base,
  testDir: "./front-shot",
  testMatch: "*.shot.ts",
  timeout: 120_000,
  retries: 0,
});
