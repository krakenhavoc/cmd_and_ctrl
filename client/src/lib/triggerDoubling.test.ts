import { describe, expect, it } from "vitest";

import { doubledRunLabel, doubledTriggerLabel } from "./triggerDoubling";

describe("doubledTriggerLabel", () => {
  it("uses the public doubler name in the compact attribution", () => {
    expect(doubledTriggerLabel("permanent-id", "Panharmonicon")).toBe("additional (Panharmonicon)");
  });

  it("does not manufacture an attribution without server metadata", () => {
    expect(doubledTriggerLabel()).toBeNull();
  });

  it("keeps attribution generic when the name is unavailable", () => {
    expect(doubledTriggerLabel("permanent-id")).toBe("additional trigger");
  });
});

describe("doubledRunLabel (#9103)", () => {
  const original = {};
  const pan = { doubled_by: "p", doubled_by_name: "Panharmonicon" };
  const yarok = { doubled_by: "y", doubled_by_name: "Yarok, the Desecrated" };

  it("says what the stack says for a row of one trigger", () => {
    expect(doubledRunLabel([pan])).toBe("additional (Panharmonicon)");
    expect(doubledRunLabel([original])).toBeNull();
  });

  it("counts a grouped row's additional triggers and names each doubler once", () => {
    expect(doubledRunLabel([original, pan, yarok])).toBe(
      "2 additional: Panharmonicon; Yarok, the Desecrated",
    );
    expect(doubledRunLabel([original, pan, original, pan])).toBe("2 additional: Panharmonicon");
    expect(doubledRunLabel([original, original])).toBeNull();
  });

  it("keeps the count when a doubler's name is unavailable", () => {
    expect(doubledRunLabel([original, { doubled_by: "p" }])).toBe("1 additional");
  });
});
