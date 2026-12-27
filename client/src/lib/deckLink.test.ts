import { describe, expect, it } from "vitest";
import { pastedLinkHost } from "./deckLink";

describe("pastedLinkHost", () => {
  it.each([
    ["https://archidekt.com/decks/123", "archidekt.com"],
    [" archidekt.com/decks/123/name\n", "archidekt.com"],
    ["www.moxfield.com/decks/abc", "moxfield.com"],
    ["https://example.com/x", "example.com"],
    ["1 Sol Ring", ""],
    ["Sol Ring", ""],
    ["", ""],
  ])("%s is on %s", (text, host) => {
    expect(pastedLinkHost(text)).toBe(host);
  });
});
