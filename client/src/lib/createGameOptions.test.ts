import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { createGame } from "./api";
import { setSession } from "./session";

// createGameOptions.test.ts — #8042: the create-table form sends
// "Casual: any card" as the same `casual` table setting the Settings
// panel changes, and Planechase on any deployment (ADR 0216 owner
// answer 3, amended 2026-12-24). Only the options asked for are sent.

let bodies: unknown[] = [];

beforeEach(() => {
  bodies = [];
  setSession({
    token: "tok",
    expiresAt: "2099-01-01T00:00:00Z",
    principal: { role: "admin", issued_at: "", expires_at: "2099-01-01T00:00:00Z" },
  });
  vi.stubGlobal(
    "fetch",
    vi.fn(async (_input: string, init: RequestInit = {}) => {
      bodies.push(typeof init.body === "string" ? JSON.parse(init.body) : undefined);
      return {
        ok: true,
        status: 201,
        statusText: "stub",
        json: async () => ({ id: "11111111-1111-1111-1111-111111111111" }),
        clone() {
          return this;
        },
      } as unknown as Response;
    }),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
  setSession(null);
});

describe("createGame options", () => {
  it("sends casual and planechase only when asked", async () => {
    await createGame("Casual table", { casual: true, planechase: true });
    await createGame("Plain table", { casual: false, planechase: false });
    expect(bodies).toEqual([
      { name: "Casual table", casual: true, planechase: true },
      { name: "Plain table" },
    ]);
  });

  // #8970 (ADR 0232).
  it("sends vanguard and ranks only when asked", async () => {
    await createGame("Avatars", { vanguard: true, ranks: true });
    await createGame("Plain table", { vanguard: false, ranks: false });
    expect(bodies).toEqual([
      { name: "Avatars", vanguard: true, ranks: true },
      { name: "Plain table" },
    ]);
  });
});
