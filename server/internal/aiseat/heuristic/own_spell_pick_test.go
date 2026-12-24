package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_spell_pick_test.go is #7629's Config.OwnSpellTakesPick, from
// judged-8f8ac39a-1745-s0: the bot's own Mystic Confluence is on the stack.

// pendingSpell puts a spell and its stack item, aimed at picks, on v's stack.
func pendingSpell(v *protocol.GameView, c protocol.CardView, picks ...string) {
	it := protocol.StackItemView{ID: c.InstanceID, Kind: "spell", Controller: c.Controller, Owner: c.Owner, SourceCardID: c.InstanceID}
	for _, id := range picks {
		it.Targets = append(it.Targets, protocol.TargetRefView{Kind: "card", ID: id})
	}
	v.Stack.Cards = append(v.Stack.Cards, c)
	v.Stack.Count = len(v.Stack.Cards)
	v.StackItems = append(v.StackItems, it)
}

// shieldSpell is Eldritch Immunity-like: its pick gets kw until end of turn.
func shieldSpell(id string, controller int, kw string) protocol.CardView {
	c := spell(id, controller, "Eldritch Immunity", "{1}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"protect"}, Targets: &[]protocol.TargetPurposeView{
		{UntilEndOfTurn: "benefit", Pump: &protocol.PumpView{Keywords: []string{kw}}}}}
	return c
}

// spellPickBoard is two opposing creatures and the bot's removal in hand,
// on an opponent's turn.
func spellPickBoard(t *testing.T) aiseat.Input {
	t.Helper()
	grip := cardID(30)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(myGrip(grip))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{creature(cardID(1), 1, "Altisaur", 6, 6), creature(cardID(2), 2, "Bear", 3, 3)},
			manaLands(3, 0, 100)...)...),
		withTurn(9, 1, "precombat_main"))
	return input(0, v, passMove(0),
		castMove(t, 0, grip, "Grip the Altisaur", cardTarget(cardID(1))),
		castMove(t, 0, grip, "Grip the Bear", cardTarget(cardID(2))))
}

func TestRemovalSkipsWhatOurOwnSpellTakes(t *testing.T) {
	// The choice of target, not its timing (#6596).
	off := heuristic.DefaultConfig()
	off.HoldInstantRemoval = false
	off.OwnSpellTakesPick = false
	confluence := spell(cardID(40), 0, "Mystic Confluence", "{3}{U}{U}")

	in := spellPickBoard(t)
	pendingSpell(&in.View, confluence, cardID(1))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got == "Grip the Altisaur" {
		t.Errorf("chose %q, which our own spell already takes", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Grip the Altisaur" {
		t.Errorf("with the switch off chose %q; the test no longer shows the difference", got)
	}

	// Our own spell only deals damage there, which may not be enough.
	in = spellPickBoard(t)
	bolt := spell(cardID(40), 0, "Shock", "{R}")
	bolt.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Damage: 2}}}
	pendingSpell(&in.View, bolt, cardID(1))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Grip the Altisaur" {
		t.Errorf("beside our own Shock chose %q, want the Altisaur", got)
	}

	// An opponent's answer is about to save it from our spell.
	in = spellPickBoard(t)
	pendingSpell(&in.View, confluence, cardID(1))
	pendingSpell(&in.View, shieldSpell(cardID(41), 1, "protection"), cardID(1))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Grip the Altisaur" {
		t.Errorf("under a protection spell chose %q, want the Altisaur", got)
	}
}
