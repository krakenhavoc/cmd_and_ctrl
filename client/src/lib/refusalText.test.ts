import { describe, expect, it } from "vitest";
import { refusalText } from "./refusalText";

const ID = "af9a3658-efd6-453d-829c-27ab81441f38";

describe("refusalText", () => {
  it("names the prompt the table waits on, without its kind or id", () => {
    expect(
      refusalText(
        `waiting on an unanswered prompt — Invasion of Ikoria — choose an opponent to protect it (choose_protector) [${ID}]`,
      ),
    ).toBe(
      "The table is waiting on a choice first: Invasion of Ikoria — choose an opponent to protect it",
    );
  });

  it("does not show the bare kind of a prompt that has no text", () => {
    expect(refusalText(`waiting on an unanswered prompt — sacrifice_choice [${ID}]`)).toBe(
      "The table is waiting on a choice first.",
    );
  });

  it("leaves every other message as the server wrote it", () => {
    expect(refusalText("you do not hold priority")).toBe("you do not hold priority");
  });
});
