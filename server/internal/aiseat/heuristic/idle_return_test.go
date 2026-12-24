package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_return_test.go is #6655's Config.ChargeIdleReturns
// (idle_return.go). `heuristic-without:ChargeIdleReturns` seats today's heuristic
// without it.

func noIdleReturns() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.ChargeIdleReturns = false
	return heuristic.NewWithConfig(cfg)
}

// chosen is the label of the move pol picks.
func chosen(t *testing.T, pol *heuristic.Policy, v protocol.GameView, moves ...legal.Move) string {
	t.Helper()
	i, _ := decideOn(t, pol, v, moves...)
	return moves[i].Label
}

const witnessLabel = "Cast Eternal Witness"

// witnessBoard is judged-c5e5ca43-668-s1 made small: three lands, with
// Eternal Witness, Three Visits and a six-drop to ramp to in hand, and
// the graveyard given. returns is what the Witness declares.
func witnessBoard(t *testing.T, returns string, commander bool, graveyard ...protocol.CardView) castBoard {
	t.Helper()
	witness := creature(cardID(30), 0, "Eternal Witness", 2, 1, func(c *protocol.CardView) {
		c.ManaCost = "{1}{G}{G}"
		c.IsCommander = commander
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return target card to hand"}}
		c.Purpose = &protocol.PurposeView{EntersReturnsToHand: returns}
	})
	visits := protocol.CardView{InstanceID: cardID(31), Name: "Three Visits", TypeLine: "Sorcery", ManaCost: "{1}{G}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true, Purpose: &protocol.PurposeView{Lands: 1, LandsUntapped: 1}}
	hydra := creature(cardID(32), 0, "Ulvenwald Hydra", 6, 6, func(c *protocol.CardView) { c.ManaCost = "{4}{G}{G}" })
	v := newView([]protocol.PlayerView{newSeat(0, withHand(witness, visits, hydra), withGraveyard(graveyard...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(swamps(3, 40)...), withTurn(13, 0, "precombat_main"))
	return castBoard{v: v, moves: []legal.Move{passMove(0), castMove(t, 0, visits.InstanceID, "Cast Three Visits"), castMove(t, 0, witness.InstanceID, witnessLabel)}}
}

func graveCard(typeLine string) protocol.CardView {
	return protocol.CardView{InstanceID: cardID(70), Name: "Grave Card", TypeLine: typeLine, ManaCost: "{2}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
}

// With an empty graveyard the ramp spell goes first and the Witness is
// kept; with the switch off the Witness is cast for its body.
func TestAnIdleReturnWaitsBehindRamp(t *testing.T) {
	b := witnessBoard(t, "card", false)
	if got := chosen(t, heuristic.New(), b.v, b.moves...); got != "Cast Three Visits" {
		t.Errorf("empty graveyard: chose %q, want Three Visits", got)
	}
	if got := chosen(t, noIdleReturns(), b.v, b.moves...); got != witnessLabel {
		t.Errorf("empty graveyard, switch off: chose %q, want the old %q", got, witnessLabel)
	}
}

// With nothing else to cast, the body is still worth the mana.
func TestAnIdleReturnIsStillCastAlone(t *testing.T) {
	b := witnessBoard(t, "card", false)
	if got := chosen(t, heuristic.New(), b.v, b.moves[0], b.moves[2]); got != witnessLabel {
		t.Errorf("nothing else to cast: chose %q, want %q", got, witnessLabel)
	}
}

// The charge is taken only when no card in the bot's graveyard is of a
// type the trigger returns, and never from a commander.
func TestTheIdleReturnChargeReadsTheGraveyard(t *testing.T) {
	for _, tc := range []struct {
		name, returns string
		commander     bool
		graveyard     []protocol.CardView
		charged       bool
	}{
		{"any card, empty", "card", false, nil, true},
		{"any card, one there", "card", false, []protocol.CardView{graveCard("Basic Land — Forest")}, false},
		{"instant or sorcery, a creature there", "instant,sorcery", false, []protocol.CardView{graveCard("Creature — Elf")}, true},
		{"instant or sorcery, a sorcery there", "instant,sorcery", false, []protocol.CardView{graveCard("Sorcery")}, false},
		{"permanent, an instant there", "permanent", false, []protocol.CardView{graveCard("Instant")}, true},
		{"permanent, a land there", "permanent", false, []protocol.CardView{graveCard("Land")}, false},
		{"undeclared, empty", "", false, nil, false},
		{"a commander, empty", "card", true, nil, false},
	} {
		b := witnessBoard(t, tc.returns, tc.commander, tc.graveyard...)
		on, off := valueOf(t, heuristic.New(), b.v, 2, b.moves...), valueOf(t, noIdleReturns(), b.v, 2, b.moves...)
		if charged := on < off-1e-9; charged != tc.charged {
			t.Errorf("%s: cast %.2f, %.2f with the switch off; want charged %v", tc.name, on, off, tc.charged)
		}
	}
}
