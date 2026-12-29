package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestPongifyTakesTheCrawlerThatKills7633 is judged-ec295ae8-2363-s3: at 4
// life, with four cards to draw before its next main phase, the bot aims
// Pongify at Scrawling Crawler. The frozen view predates the Crawler's
// drawer_loses_life and a single window carries no history, so the position
// stays a known miss. Here the row is stamped with what the catalog now
// declares, and the policy sees the bot's previous turn with the judge's four
// more cards in the library.
func TestPongifyTakesTheCrawlerThatKills7633(t *testing.T) {
	const id = "judged-ec295ae8-2363-s3"
	load := func() Position {
		for _, p := range loadStrength(t) {
			if p.ID != id {
				continue
			}
			// A private copy: loadStrength's positions are shared.
			own, err := LoadFile(p.path)
			if err != nil {
				t.Fatal(err)
			}
			stamped := false
			for i := range own.Input.View.Battlefield.Cards {
				c := &own.Input.View.Battlefield.Cards[i]
				if c.Name != "Scrawling Crawler" {
					continue
				}
				for j := range c.AbilityRows {
					if r := &c.AbilityRows[j]; r.Label == "That player loses 1 life" {
						r.Purpose = &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1}
						stamped = true
					}
				}
			}
			if !stamped {
				t.Fatalf("%s: no Scrawling Crawler life-loss row to stamp", id)
			}
			return own
		}
		t.Fatalf("%s is not in %s", id, strengthDir)
		return Position{}
	}
	play := func(cfg heuristic.Config) Result {
		ctx, pol := context.Background(), heuristic.NewWithConfig(cfg)
		before := load()
		before.Input.View.Turn.Number--
		for i := range before.Input.View.Seats {
			if s := &before.Input.View.Seats[i]; s.ID == before.Input.Seat.String() {
				s.Library.Count += 4
			}
		}
		if _, err := pol.Decide(ctx, before.Input); err != nil {
			t.Fatal(err)
		}
		return Run(ctx, []Position{load()}, pol, RunOptions{}).Results[0]
	}
	if r := play(heuristic.DefaultConfig()); r.Outcome != OutcomeAgree {
		t.Errorf("today's heuristic chose %q (%s)", r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.PriceLethalDrawPunisher = false
	// #10034 (seen_drain_lethal.go): the log shows the Crawler's drains
	// too, which fixes the unstamped position on its own.
	off.SeenDrainKills = false
	if r := play(off); r.Outcome == OutcomeAgree {
		t.Error("with PriceLethalDrawPunisher off it still agrees; the switch is not what fixes it")
	}
}
