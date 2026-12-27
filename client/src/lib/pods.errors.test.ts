import { describe, expect, it } from "vitest";
import { LobbyApiError } from "./session";
import { podErrorLine } from "./pods";

// #8809: a member or invite that went while the page was open is not a
// pod that went.
describe("podErrorLine", () => {
  it("tells a gone person or invite from a gone pod", () => {
    const line = (m: string) => podErrorLine(new LobbyApiError(404, m));
    expect(line("no such pod")).toBe("That pod isn’t there any more.");
    expect(line("no such pod invite")).toBe("That invite isn’t waiting any more.");
    expect(line("no such member")).toBe("They aren’t in this pod any more.");
    expect(line("no such friend; you can invite one of your friends")).toBe(
      "They aren’t on your friends list any more.",
    );
  });
});
