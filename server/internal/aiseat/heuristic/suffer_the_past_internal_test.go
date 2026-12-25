package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// suffer_the_past_internal_test.go is #7420 (#3615 judged39): Suffer the
// Past's card clause now declares ExilesFromGraveyard, so
// graveyardExileValue (Config.PriceGraveyardExile, #4559) prices a card
// of the bot's own graveyard as a cost, not as recursion.

// withSufferDeclared is the judged39 window as today's catalog declares
// Suffer the Past: the frozen view predates the declaration, so the test
// adds the entry the card's Spec now carries.
func withSufferDeclared(in aiseat.Input) aiseat.Input {
	for i := range in.View.Seats {
		hand := in.View.Seats[i].Hand.Cards
		for j := range hand {
			if hand[j].Name != "Suffer the Past" {
				continue
			}
			p := *hand[j].Purpose
			p.Targets = &[]protocol.TargetPurposeView{{Slot: 1, Exiles: true}}
			hand[j].Purpose = &p
		}
	}
	return in
}

// TestSufferThePastIsNotAimedAtItsOwnGraveyard: judged39's
// judged-668cd9fa-909-s0 (seed 7390910, round 2). As frozen, the bot
// casts it for X=2 at its own Cultivate and Sol Ring. With the card
// clause declared it does not aim it at its own graveyard, and with
// PriceGraveyardExile off it does again.
func TestSufferThePastIsNotAimedAtItsOwnGraveyard(t *testing.T) {
	const self = "targeting heuristic0 "
	pick := func(cfg Config, in aiseat.Input) string {
		// #8035: the bot's own Llanowar Elves is on the stack, and since
		// CastWaitsForOwnManaSpell every cast waits for it. Off here, so
		// the test still reads the cast's own price.
		cfg.CastWaitsForOwnManaSpell = false
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	if got := pick(DefaultConfig(), loadStrengthPosition(t, "judged-668cd9fa-909-s0")); !strings.Contains(got, self) {
		t.Errorf("as frozen the bot chose %q; the test no longer shows the miss", got)
	}
	if got := pick(DefaultConfig(), withSufferDeclared(loadStrengthPosition(t, "judged-668cd9fa-909-s0"))); strings.Contains(got, self) {
		t.Errorf("declared, the bot chose %q: it exiles its own graveyard", got)
	}
	off := DefaultConfig()
	off.PriceGraveyardExile = false
	if got := pick(off, withSufferDeclared(loadStrengthPosition(t, "judged-668cd9fa-909-s0"))); !strings.Contains(got, self) {
		t.Errorf("PriceGraveyardExile off, the bot chose %q; the switch no longer gates the fix", got)
	}
}

// TestSufferThePastTakesTheOpponentsGraveyard is #3615's
// judged-1d81f8a9-1496-s2 (#7617): X=5 at the bot's own graveyard for a
// net 0 life, exiling the card types both Tarmogoyfs count. Declared, it
// aims the spell as the judge accepts, and with PriceGraveyardExile
// off its own graveyard again.
func TestSufferThePastTakesTheOpponentsGraveyard(t *testing.T) {
	const id, self = "judged-1d81f8a9-1496-s2", "Suffer the Past for X=5 targeting heuristic2 "
	pick := func(cfg Config, in aiseat.Input) string { return topLabel(t, cfg, in) }
	if got := pick(DefaultConfig(), loadStrengthPosition(t, id)); !strings.Contains(got, self) {
		t.Errorf("as frozen the bot chose %q; the test no longer shows the miss", got)
	}
	// The best Suffer the Past, not the best play: since #6699 sizes
	// Lhurgoyf by every graveyard (a 7/8 here), casting it comes first, a
	// play the judge neither accepts nor rejects.
	in, best := withSufferDeclared(loadStrengthPosition(t, id)), ""
	for _, c := range NewWithConfig(DefaultConfig()).Rank(context.Background(), in) {
		if l := in.Moves[c.Index].Label; strings.Contains(l, "Suffer the Past") {
			best = l
			break
		}
	}
	if !strings.Contains(best, "Suffer the Past for X=5 targeting heuristic1 ") {
		t.Errorf("declared, the best Suffer the Past is %q, want X=5 on heuristic1", best)
	}
	if got := pick(DefaultConfig(), in); strings.Contains(got, self) {
		t.Errorf("declared, the bot chose %q: it exiles its own graveyard", got)
	}
	off := DefaultConfig()
	off.PriceGraveyardExile = false
	if got := pick(off, withSufferDeclared(loadStrengthPosition(t, id))); !strings.Contains(got, self) {
		t.Errorf("PriceGraveyardExile off, the bot chose %q; the switch no longer gates the fix", got)
	}
}
