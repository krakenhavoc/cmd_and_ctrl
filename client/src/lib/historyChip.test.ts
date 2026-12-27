import { describe, expect, it } from "vitest";

import lobby from "../routes/Lobby.svelte?raw";

// #9024: History's Result chip holds the winner's name, which can be
// longer than its 132px column. jsdom lays nothing out, so this pins the
// rules that keep a long name inside: it wraps, anywhere if it must, no
// wider than the column, and the chip grows with it.
describe("History's result chip", () => {
  const rule = /^ {2}\.chip\.result \{([^}]*)\}/m.exec(lobby)?.[1] ?? "";

  it("wraps a long name inside its column", () => {
    expect(rule).toMatch(/white-space: normal;/);
    expect(rule).toMatch(/overflow-wrap: anywhere;/);
    expect(rule).toMatch(/max-width: 100%;/);
    expect(rule).toMatch(/[^-]height: auto;/);
  });

  it("comes after the shared chip rule it overrides", () => {
    expect(lobby.indexOf("  .chip.result {")).toBeGreaterThan(lobby.indexOf("\n  .chip {"));
  });
});
