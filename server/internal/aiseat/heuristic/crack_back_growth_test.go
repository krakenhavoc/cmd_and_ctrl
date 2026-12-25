package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back_growth_test.go pins Config.CrackBackTeamGrowth (#7546,
// crack_back_growth.go).

// growthRowBoard is the bot on 12 with one Bear, seat 1 open with six
// lands, and seat 2 with a tapped 4/4 beside Olivia's row on a permanent
// of its own, twelve lands and `treasures` Treasures. Seat 1's lands keep
// it from being far behind: with nothing at all its share of the threat
// priced the Bear's 2 at threatDamageScale's 0.25 floor (#8030), under
// the pass bar, and the attack these tests weigh was never offered.
func growthRowBoard(t *testing.T, treasures int) aiseat.Input {
	src := land(cardID(800), 2)
	src.Name, src.TypeLine = "Outlaws' Ledger", "Enchantment"
	so := &protocol.LegalTargetsView{Min: 2, Max: 2}
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Bear", 2, 2),
		creature(cardID(900), 2, "Ogre", 4, 4, tapped()),
	}
	for i := range treasures {
		id := cardID(300 + i)
		cards = append(cards, treasure(id, 2))
		so.Cards = append(so.Cards, id)
	}
	src.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Label: "{3}, Sacrifice two Treasures: Put two +1/+1 counters on each creature you control.", ManaCost: "{3}",
		SacrificeOptions: so, Purpose: &protocol.PurposeView{TeamCounters: 2},
	}}
	cards = append(cards, src)
	cards = append(cards, manaLands(12, 2, 200)...)
	cards = append(cards, manaLands(6, 1, 400)...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(12)), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(21, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1))
}

// Four activations make the 4/4 a 12/12, lethal at 12 life: the Bear, the
// one blocker, stays home. Read at 4 power it left.
func TestBlockerStaysHomeAgainstATeamItsSeatCanGrow(t *testing.T) {
	in := growthRowBoard(t, 8)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Pass") {
		t.Fatalf("decided %q (%s); seat 2 grows the 4/4 to 12/12, so the Bear stays home", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.CrackBackTeamGrowth = false })
	if got := chose(t, in, off); !strings.Contains(got, "Attack") {
		t.Fatalf("switch off: decided %q (%s); want the old attack", got, off.Reason)
	}
}

// With one Treasure the row can't be paid once, whatever the lands make.
func TestTeamGrowthNeedsItsSacrifice(t *testing.T) {
	in := growthRowBoard(t, 1)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); one Treasure pays for no growth, so the Bear attacks", got, d.Reason)
	}
}
