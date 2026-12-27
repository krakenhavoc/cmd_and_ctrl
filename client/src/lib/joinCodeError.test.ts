import { afterEach, describe, expect, it, vi } from "vitest";
import { joinCodeError } from "./joinCodeError";
import { authFetch, currentSession, LobbyApiError, setSession, type Session } from "./session";

const signedIn = {
  token: "t1",
  expiresAt: new Date(Date.now() + 3_600_000).toISOString(),
  principal: { role: "identified", user_id: "11111111-1111-4111-8111-111111111111" },
} as unknown as Session;

function answer401(error: string): void {
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => new Response(JSON.stringify({ error }), { status: 401 })),
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
  setSession(null);
});

describe("a refused invite code (#8908)", () => {
  it.each(["lobby: invalid invite token", "lobby: invalid or expired reclaim link"])(
    "keeps the session on %s",
    async (error) => {
      setSession(signedIn);
      answer401(error);
      await expect(authFetch("/join", { method: "POST" })).rejects.toMatchObject({
        status: 401,
        message: error,
      });
      expect(currentSession()?.token).toBe("t1");
    },
  );

  it("still drops the session on any other 401", async () => {
    setSession(signedIn);
    answer401("unauthorized");
    await expect(authFetch("/me")).rejects.toMatchObject({ message: "session expired" });
    expect(currentSession()).toBeNull();
  });

  it("says what is wrong with the code in plain words", () => {
    const say = (status: number, msg: string) => joinCodeError(new LobbyApiError(status, msg));
    expect(say(401, "lobby: invalid invite token")).toMatch(/code doesn’t work/);
    expect(say(409, "lobby: game is full")).toMatch(/table is full/);
    expect(say(409, "lobby: game already started")).toMatch(/already started/);
    expect(joinCodeError(new TypeError("network"))).toMatch(/Couldn’t join/);
  });
});
