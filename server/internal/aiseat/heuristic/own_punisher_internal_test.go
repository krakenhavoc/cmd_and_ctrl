package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// own_punisher_internal_test.go is #6724's Config.PriceOwnDrawPunishers
// (symmetric_draw.go).

// folioUnderCrawler is judged-ca6e3e44-1248-s0 (group-hug, seed 123507,
// round 6). Its frozen view was refreshed with what a live view now
// sends: Scrawling Crawler's "whenever an opponent draws a card, that
// player loses 1 life" row declares Fires opponent_draw with
// DrawerLosesLife 1.
func folioUnderCrawler(t *testing.T) aiseat.Input {
	t.Helper()
	in := loadStrengthPosition(t, "judged-ca6e3e44-1248-s0")
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name != "Scrawling Crawler" {
			continue
		}
		for j := range c.AbilityRows {
			if pv := c.AbilityRows[j].Purpose; strings.Contains(c.AbilityRows[j].Label, "loses 1 life") &&
				pv != nil && pv.Fires == "opponent_draw" && pv.DrawerLosesLife == 1 {
				return in
			}
		}
	}
	t.Fatal("the position's Scrawling Crawler does not declare its drain row")
	return in
}

// TestFolioKillsThroughScrawlingCrawler: Folio of Fancies for X=1 makes
// heuristic2, on 1 life, draw into the bot's Crawler. With the switch the
// bot activates it; without it the draw is a gift and the bot passes.
func TestFolioKillsThroughScrawlingCrawler(t *testing.T) {
	in := folioUnderCrawler(t)
	const folio = "Folio of Fancies: {X}{X}, {T}: Each player draws X cards. for X=1"
	if got := decideLabel(t, DefaultConfig(), in); got != folio {
		t.Errorf("with PriceOwnDrawPunishers the bot chose %q, want %q", got, folio)
	}
	off := DefaultConfig()
	off.PriceOwnDrawPunishers = false
	if got := decideLabel(t, off, in); got == folio {
		t.Error("without PriceOwnDrawPunishers the bot still activates Folio; the switch is not what finds the kill")
	}
}

// TestOwnPunisherDrainReadsTheBoard: the drain is the punisher's life
// times X at each live opponent, LethalBonus for each it kills, and
// nothing without a punisher of the bot's own (an opponent's Crawler
// punishes the bot, not them).
func TestOwnPunisherDrainReadsTheBoard(t *testing.T) {
	in := folioUnderCrawler(t)
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	cfg := p.cfg
	// heuristic2 on 1 dies; heuristic3 on 36 loses 1; heuristic1 is out.
	want := 2*cfg.DamageToOpponent + cfg.LethalBonus
	if got := p.ownPunisherDrain(st, 1); got != want {
		t.Errorf("X=1: drain %.2f, want %.2f", got, want)
	}
	if got := p.ownPunisherDrain(st, 0); got != 0 {
		t.Errorf("X=0: drain %.2f, want 0", got)
	}
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Scrawling Crawler" {
			c.Controller = "someone else"
		}
	}
	if got := p.ownPunisherDrain(p.newState(in), 1); got != 0 {
		t.Errorf("an opponent's Crawler: drain %.2f, want 0", got)
	}
}
