import { describe, expect, it } from "vitest";
import { searchQuery, searchText } from "./searchText";

describe("searchText", () => {
  it("folds accents, curly quotes, long hyphens and runs of spaces", () => {
    expect(searchText("Lim-Dûl’s  Vault")).toBe("lim-dul's vault");
    expect(searchText("Lim\u2011Du\u0302l\u00a0Vault")).toBe("lim-dul vault");
    expect(searchText("Æther Vial")).toBe("aether vial");
  });

  it("keeps lines apart, so a search never matches across two of them", () => {
    expect(searchText("Flying\nHaste")).toBe("flying\nhaste");
  });

  it("trims what was typed", () => {
    expect(searchQuery("  Sol   Ring ")).toBe("sol ring");
    expect(searchQuery("   ")).toBe("");
  });
});
