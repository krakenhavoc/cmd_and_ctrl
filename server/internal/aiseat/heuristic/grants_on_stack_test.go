package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// grants_on_stack_test.go — Config.GrantsOnStack (own_stack.go, #7353).
// Found by data36.
// Seed 836904 B, turn 9: m3c-creative-energy's seat activated Aethersphere
// Harvester's "Pay {E}: This Vehicle gains lifelink until end of turn" 26
// times in its declare-attackers step, where no pass is on offer, before
// the attacks it owed. The keyword does not stack, so 25 energy went for
// nothing, and the 26 resolutions tripped the CR 732 loop breaker.

const harvesterLifelink = "Pay {E}: This Vehicle gains lifelink until end of turn."

// harvester is a crewed Aethersphere Harvester as the wire sends it.
func harvester(id string, controller int, extra ...string) protocol.CardView {
	c := creature(id, controller, "Aethersphere Harvester", 3, 5, keywords("flying"))
	c.TypeLine = "Artifact Creature — Vehicle"
	answers := append([]string{"combat_grant"}, extra...)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: harvesterLifelink,
		Purpose: &protocol.PurposeView{Answers: &answers}}}
	return c
}

func harvesterItem(src string) protocol.StackItemView {
	return protocol.StackItemView{ID: "item-lifelink", Kind: "activated", Controller: seatID(0).String(),
		SourceCardID: src, Label: harvesterLifelink}
}

// harvesterBoard is seat 0's declare-attackers step: the Harvester and a
// 2/2 that owes an attack into a 6/6, and no pass on offer.
func harvesterBoard(t *testing.T, extra ...string) (protocol.GameView, []legal.Move) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(harvester(cardID(1), 0, extra...), creature(cardID(2), 0, "Goaded Bear", 2, 2),
			creature(cardID(40), 1, "Craw Wurm", 6, 6)),
		withTurn(9, 0, "declare_attackers"))
	v.Turn.PriorityHolder = 0
	lifelink := activateMove(t, 0, cardID(1), "Aethersphere Harvester: "+harvesterLifelink, nil)
	owed := attackMove(t, 0, cardID(2), 1)
	owed.AlwaysLegal = true
	return v, []legal.Move{lifelink, owed}
}

func TestALifelinkGrantIsNotStackedOnItself(t *testing.T) {
	v, moves := harvesterBoard(t)
	withStackItems(harvesterItem(cardID(1)))(&v)
	old := withConfig(func(c *heuristic.Config) { c.GrantsOnStack = false })
	if i, why := decideOn(t, old, v, moves...); i != 0 {
		t.Fatalf("back-out chose %q (%s); want it to reproduce the second lifelink", moves[i].Label, why)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("chose %q (%s); want the attack: the lifelink on the stack already gives the Vehicle lifelink", moves[i].Label, why)
	}
}

func TestTheFirstLifelinkGrantIsStillPriced(t *testing.T) {
	for _, tc := range []struct {
		name  string
		extra []string
		item  *protocol.StackItemView
	}{
		{"an empty stack", nil, nil},
		{"another permanent's item", nil, &protocol.StackItemView{ID: "x", Kind: "activated", Controller: seatID(0).String(), SourceCardID: cardID(3), Label: harvesterLifelink}},
		{"an opponent's item", nil, &protocol.StackItemView{ID: "x", Kind: "activated", Controller: seatID(1).String(), SourceCardID: cardID(1), Label: harvesterLifelink}},
		{"a row that also pumps", []string{"pump"}, &protocol.StackItemView{ID: "x", Kind: "activated", Controller: seatID(0).String(), SourceCardID: cardID(1), Label: harvesterLifelink}},
	} {
		v, moves := harvesterBoard(t, tc.extra...)
		if tc.item != nil {
			withStackItems(*tc.item)(&v)
		}
		a, _ := decideOn(t, heuristic.New(), v, moves...)
		b, _ := decideOn(t, withConfig(func(c *heuristic.Config) { c.GrantsOnStack = false }), v, moves...)
		if a != b {
			t.Errorf("%s: the switch changed the pick, %q against %q", tc.name, moves[a].Label, moves[b].Label)
		}
	}
}
