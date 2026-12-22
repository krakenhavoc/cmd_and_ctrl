package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// augury_put_test.go is #7259: Aminatou's Augury's "you may put a land
// card from among them onto the battlefield" was declined in a land
// audit game (otc grand-larceny, seed 250107, seat 1, turn 12): the
// prompt declared no destination, so the exile-put rule
// (Config.PriceExilePuts) did not read it and "choose nothing", offered
// first, won at choose_cards' flat price. The prompt now declares the
// battlefield.

const auguryPutID = "choice-augury"

func auguryPick(t *testing.T, dest string) string {
	t.Helper()
	swamp := land(cardID(11), 0)
	swamp.Name, swamp.TypeLine = "Swamp", "Basic Land — Swamp"
	swamp.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{B}"}}
	island := land(cardID(12), 0)
	island.Name, island.TypeLine = "Island", "Basic Land — Island"
	island.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}}
	opts := []protocol.CardView{swamp, island}
	ch := libraryChoice(auguryPutID, "Aminatou's Augury — you may put a land card from among them onto the battlefield", 0, 1, opts...)
	ch.ChooseDestination = dest
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(lands(5)...),
		withExile(opts...),
		withTurn(9, 0, "precombat_main"),
		withChoice(ch))
	moves := []legal.Move{choiceMove(t, 0, auguryPutID, "choose nothing", ids())}
	for _, c := range opts {
		moves = append(moves, choiceMove(t, 0, auguryPutID, "choose "+c.Name, ids(c.InstanceID)))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, heuristic.New(), in))
}

// With the destination declared the free land is taken; without it the
// flat price keeps the first offer, nothing.
func TestAuguryPutsTheFreeLand(t *testing.T) {
	if got := auguryPick(t, "battlefield"); got == "choose nothing" {
		t.Errorf("declared onto the battlefield, chose %q: the free land was declined", got)
	}
	if got := auguryPick(t, ""); got != "choose nothing" {
		t.Errorf("no destination declared, chose %q; want the enumerator's first offer (the test no longer shows the difference)", got)
	}
}
