// commandStripFan.render.test.ts — #10245. An Oathbreaker deck always has
// two cards in the command zone, and a top-row opponent's second card,
// the signature spell, ran under their avatar and life: #8854's fan only
// kept each card's left edge short of the avatar. jsdom lays nothing out,
// so this pins the rule's arithmetic, evaluated the way the browser does
// for the sizes measured on the issue; the pictures are on the READY.

import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const css = readFileSync(
  join(process.cwd(), "src/lib/components/board/PlayerPanel.svelte"),
  "utf8",
).replace(/\s+/g, " ");

// The fan, as the CSS computes it: the card height, and each later
// card's step from the one before.
function fan(o: { seatSide: number; cardH: number; cards: number; left?: number }) {
  const room = o.seatSide - 24 - 4;
  const fanRoom = o.seatSide - 4;
  const left = o.left ?? 0;
  const h = Math.min(
    Math.max(168, o.cardH),
    (room * 7) / 5,
    (fanRoom * 7) / 5 / (1 + (o.cards - 1) / 2),
  );
  const w = (h * 5) / 7;
  const step =
    o.cards > 1 ? Math.min(w + 4, Math.max(30, (fanRoom - w - left) / (o.cards - 1))) : 0;
  return { w, step, end: left + w + step * (o.cards - 1) };
}

describe("a top-row opponent's command strip ends short of their avatar (#10245)", () => {
  it("is the rule the stylesheet has", () => {
    expect(css).toContain("--fan-room: calc(var(--seat-side) - 4px);");
    expect(css).toContain(
      "--strip-h: min( max(168px, var(--card-h)), var(--strip-room) * 7 / 5, var(--fan-room) * 7 / 5 / (1 + (var(--strip-cards, 1) - 1) / 2) );",
    );
    expect(css).toContain(
      "max( var(--strip-edge), (var(--fan-room) - var(--card-w) - var(--strip-left)) / (var(--strip-cards) - 1) )",
    );
  });

  for (const seatSide of [150, 200, 250, 300]) {
    for (const cardH of [120, 168, 214, 300]) {
      it(`one card is the room's width, as before (seat side ${seatSide}, card ${cardH})`, () => {
        const one = fan({ seatSide, cardH, cards: 1 });
        expect(one.w).toBeCloseTo(
          (Math.min(Math.max(168, cardH), ((seatSide - 28) * 7) / 5) * 5) / 7,
        );
      });
      for (const cards of [2, 3]) {
        it(`${cards} cards end short of the avatar, each earlier one half shown (seat side ${seatSide}, card ${cardH})`, () => {
          const f = fan({ seatSide, cardH, cards });
          expect(f.end).toBeLessThanOrEqual(seatSide - 4 + 1e-9);
          expect(f.step).toBeGreaterThanOrEqual(Math.min(f.w / 2, f.w + 4) - 1e-9);
        });
      }
    }
  }
});
