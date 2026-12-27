import { afterEach, describe, expect, it } from "vitest";
import {
  REMOVED_NOTICE,
  dropDeadSession,
  removedNotice,
  sessionLeft,
  setSession,
  type Session,
} from "./session";

const live: Session = {
  token: "t",
  expiresAt: new Date(Date.now() + 3_600_000).toISOString(),
  principal: { role: "identified", user_id: "u1", issued_at: "", expires_at: "" },
} as Session;

// Which ending of a session gives up the way back to a table (#8933).
describe("sessionLeft", () => {
  afterEach(() => {
    removedNotice.set("");
    setSession(null);
  });

  it("is true after signing out", () => {
    setSession(live);
    setSession(null);
    expect(sessionLeft()).toBe(true);
  });

  it("is false after a session the server no longer knows", () => {
    setSession(live);
    dropDeadSession(live);
    expect(sessionLeft()).toBe(false);
  });

  it("is true after a removal from the table", () => {
    setSession(live);
    removedNotice.set(REMOVED_NOTICE);
    dropDeadSession(live, REMOVED_NOTICE);
    expect(sessionLeft()).toBe(true);
  });
});
