// --fg-dim is 2.9 to 3.9:1 on the ordinary skins, too faint for text
// (WCAG AA asks for 4.5:1), so words use --fg-muted (DESIGN.md §2). This
// lists the only rules that may colour with --fg-dim: placeholders,
// disabled controls, and marks that are not words. Developer tools are
// left out.
import { readdirSync, readFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { describe, expect, it } from "vitest";

const src = resolve(__dirname, "..");

const ALLOWED = [
  "app.css input::placeholder, textarea::placeholder",
  "lib/components/DeckPicker.svelte .filter::placeholder",
  "lib/components/HelpMenu.svelte .mi:disabled",
  "lib/components/SetPicker.svelte .box",
  "lib/components/ShopLinks.svelte .sep",
  "lib/components/SiteHeader.svelte .caret",
  "lib/components/board/ChoicePromptModal.svelte .run-move:disabled",
  "lib/components/board/FinalBoardModal.svelte .sep",
  "lib/components/board/GameLogPanel.svelte .log-icon",
  "lib/components/board/StackLinger.svelte .no-art",
  "lib/components/board/ZoneBrowserModal.svelte .sep",
  "routes/Catalog.svelte .gap",
  "routes/Roadmap.svelte .dash",
  "routes/Roadmap.svelte .sep",
];

function styleFiles(): string[] {
  return (readdirSync(src, { recursive: true }) as string[])
    .map((f) => f.replaceAll("\\", "/"))
    .filter((f) => /\.(svelte|css)$/.test(f))
    .filter((f) => !f.includes("/dev/") && !f.endsWith("/CardSpawner.svelte"));
}

describe("--fg-dim", () => {
  it("colours no words", () => {
    const found: string[] = [];
    for (const f of styleFiles()) {
      const css = readFileSync(join(src, f), "utf8").replace(/\/\*[\s\S]*?\*\//g, "");
      for (const m of css.matchAll(/([^{};>]+)\{([^{}]*)\}/g)) {
        if (/(?:^|[\s;])color:\s*var\(--fg-dim/.test(m[2])) {
          found.push(`${f} ${m[1].trim().replace(/\s+/g, " ")}`);
        }
      }
    }
    expect(found.sort()).toEqual([...ALLOWED].sort());
  });
});
