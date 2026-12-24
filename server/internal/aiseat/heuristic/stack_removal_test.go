package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_removal_test.go is #3615's Config.PriceStackRemoval: undeclared
// removal already on the stack counts as removal on removal.

func noStackRemoval() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceStackRemoval = false
	// #6596: the removal is weighed against what the stack already
	// removes, so it is not also held for an opponent's turn.
	c.HoldInstantRemoval = false
	// #7629: nor kept because the bot's own spell already takes the pick.
	c.OwnSpellTakesPick = false
	return heuristic.NewWithConfig(c)
}

// unmaking is a removal spell on the stack that declares only that it
// removes, as Anguished Unmaking does.
func unmaking(controller int, spellID, target string) (protocol.CardView, protocol.StackItemView) {
	c := spell(spellID, controller, "Anguished Unmaking", "{1}{W}{B}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c, protocol.StackItemView{
		ID: "item-" + spellID, Kind: "spell", Controller: seatID(controller).String(),
		SourceCardID: spellID, Targets: []protocol.TargetRefView{{Kind: "card", ID: target}},
	}
}

// The arena's case: the bot's own Anguished Unmaking is on the stack at a
// 7/7, and it is offered its Doom Blade at the same 7/7. It keeps the
// Doom Blade; with the price off it casts it.
func TestNoDoomBladeOnTopOfItsOwnUnmaking(t *testing.T) {
	baloth := creature(cardID(1), 1, "Thunderfoot Baloth", 7, 7)
	mine := cardID(20)
	blade := spell(mine, 0, "Doom Blade", "{1}{B}")
	blade.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c, it := unmaking(0, cardID(30), baloth.InstanceID)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(blade)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{baloth}, manaLands(2, 0, 100)...)...),
		withStack(c), withStackItems(it), withTurn(9, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0), castMove(t, 0, mine, "Doom Blade the Baloth", cardTarget(baloth.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep Doom Blade", got)
	}
	if got := chose(t, in, decide(t, noStackRemoval(), in)); got == "Pass priority" {
		t.Errorf("with PriceStackRemoval off the heuristic passed; the test no longer shows the difference")
	}
}

// An indestructible target is not counted removed: the pending spell may
// only destroy it.
func TestStackRemovalDoesNotDoomAnIndestructiblePermanent(t *testing.T) {
	god := creature(cardID(1), 1, "God", 6, 5, func(c *protocol.CardView) { c.Abilities = []string{"indestructible"} })
	mine := cardID(20)
	path := spell(mine, 0, "Path to Exile", "{W}")
	path.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c, it := unmaking(2, cardID(30), god.InstanceID)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(path)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{god}, manaLands(1, 0, 100)...)...),
		withStack(c), withStackItems(it), withTurn(9, 2, "precombat_main"),
	)
	in := input(0, v, passMove(0), castMove(t, 0, mine, "Path the God", cardTarget(god.InstanceID)))
	on := rankValue(t, heuristic.New(), in, "Path the God")
	off := rankValue(t, noStackRemoval(), in, "Path the God")
	if !nearly(on, off) {
		t.Errorf("Path at an indestructible God under a pending removal priced %.3f, want the unchanged %.3f", on, off)
	}
}
