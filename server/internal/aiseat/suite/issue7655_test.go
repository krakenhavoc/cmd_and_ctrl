package suite

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue7655_test.go: two #7655 windows whose frozen views predate the
// declarations that fix them, so as captured they stay known misses. Each
// test stamps the declaration a live view carries now.

// TestFolioPosition7655WithTheMillStamped: in its own upkeep the bot
// activates Folio of Fancies, whose mill takes the last 18 cards of an
// opponent holding 21.
func TestFolioPosition7655WithTheMillStamped(t *testing.T) {
	pos := issue7652Position(t, "judged-51f47ea7-3285-s1")
	stamped := 0
	cards := pos.Input.View.Battlefield.Cards
	for i := range cards {
		for j := range cards[i].ActivatedAbilities {
			if a := &cards[i].ActivatedAbilities[j]; cards[i].Name == "Folio of Fancies" && a.Index == 1 {
				a.Purpose = &protocol.PurposeView{EachOpponentMillsCounted: "cards_in_their_hand"}
				stamped++
			}
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d rows, want 1", stamped)
	}
	check7652(t, pos, func(c *heuristic.Config) { c.PriceDeckingMills = false })
	check7652(t, pos, func(c *heuristic.Config) { c.DeckingMillBeforeMain = false })
}

// TestChandrasIgnitionPosition7655WithTheSweepStamped: Valgavoth's 8 to
// each opponent and its attack kill the opponent on 14, past the Blood Pact
// line that has a point less to spare.
func TestChandrasIgnitionPosition7655WithTheSweepStamped(t *testing.T) {
	pos := issue7652Position(t, "judged-207ddd13-1306-s2")
	stamped := 0
	for s := range pos.Input.View.Seats {
		hand := pos.Input.View.Seats[s].Hand.Cards
		for i := range hand {
			if hand[i].Name == "Chandra's Ignition" {
				hand[i].Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage",
					AmountCounted: "target_power", SparesTarget: true, DamagesOpponents: true}}
				stamped++
			}
		}
	}
	if stamped != 1 {
		t.Fatalf("stamped %d cards, want 1", stamped)
	}
	check7652(t, pos, func(c *heuristic.Config) { c.PriceSweepOpponentDamage = false })
}
