package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// teferiMinusBoard is seed 19211006 round 16 in small: the bot's Teferi,
// Time Raveler with its −3 offered at no target and at each of the bot's
// own permanents, the opponents with nothing it can take.
func teferiMinusBoard(t *testing.T, extra []viewOpt, picks ...protocol.CardView) aiseat.Input {
	t.Helper()
	minus := -3
	teferi := protocol.CardView{
		InstanceID: cardID(1), Name: "Teferi, Time Raveler", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Teferi", ManaCost: "{1}{W}{U}", KnownByYou: true, Counters: map[string]int{"loyalty": 7},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 1, LoyaltyCost: &minus, Label: "−3: Return up to one target artifact, creature, or enchantment to its owner's hand. Draw a card.",
			TargetMode: "permanent", Purpose: &protocol.PurposeView{Draws: 1, RemovesByBounce: true},
		}},
	}
	board := append(lands(8), teferi)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(55)), newSeat(1, withLife(37)), newSeat(2, withLife(20)), newSeat(3, withLife(32))},
		append([]viewOpt{withBattlefield(append(board, picks...)...), withTurn(61, 0, "precombat_main")}, extra...)...)
	none := legal.Move{Kind: legal.KindActivate, Type: legal.TypeActivateAbility, Player: seatID(0), Label: "Teferi -3 at nothing"}
	none.Params = mustJSON(t, map[string]any{"source_card_id": teferi.InstanceID, "ability_index": 1})
	moves := []legal.Move{passMove(0), none}
	for _, p := range picks {
		m := legal.Move{Kind: legal.KindActivate, Type: legal.TypeActivateAbility, Player: seatID(0), Label: "Teferi -3 at " + p.Name}
		m.Params = mustJSON(t, map[string]any{"source_card_id": teferi.InstanceID, "ability_index": 1,
			"targets": []map[string]any{{"kind": "card", "id": p.InstanceID}}})
		moves = append(moves, m)
	}
	return input(0, v, moves...)
}

func atraxaOfOwn() protocol.CardView {
	atraxa := creature(cardID(30), 0, "Atraxa, Praetors' Voice", 4, 4, costs("{G}{W}{U}{B}"), keywords("flying", "vigilance", "deathtouch", "lifelink"))
	atraxa.IsCommander = true
	return atraxa
}

// The −3 draws and takes nothing when every pick is the bot's own: each
// pick costs its recast, the commander most. Off, every own pick is
// worth a pump's +0.40 over the bare draw, and the first, the commander,
// goes.
func TestTeferiDoesNotReturnItsOwnCommander(t *testing.T) {
	in := teferiMinusBoard(t, nil, atraxaOfOwn(), creatureToken(31, "Spirit", 2, 2),
		creature(cardID(32), 0, "Esper Sentinel", 1, 1, costs("{W}")))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Teferi -3 at nothing" {
		t.Errorf("chose %q, want the −3 at nothing", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.BounceTriggerSparesOwn = false })
	if got := chose(t, in, decide(t, off, in)); got != "Teferi -3 at Atraxa, Praetors' Voice" {
		t.Errorf("switch off chose %q, want the commander; the test no longer shows the difference", got)
	}
}

// The commander ranks last of the own picks: its recast and a turn of its
// attack cost more than a one-mana creature's.
func TestTeferiOwnPicksRankByRecast(t *testing.T) {
	in := teferiMinusBoard(t, nil, atraxaOfOwn(), creature(cardID(32), 0, "Esper Sentinel", 1, 1, costs("{W}")))
	if a, e := valueOfMove(t, heuristic.New(), in, 2), valueOfMove(t, heuristic.New(), in, 3); a >= e {
		t.Errorf("Atraxa's pick is %.2f, Esper Sentinel's %.2f; want the commander dearer", a, e)
	}
}

// A permanent of the bot's own that an opponent's removal on the stack
// already takes keeps the price it had: the bounce is how it is saved.
func TestADoomedOwnPickKeepsItsBouncePrice(t *testing.T) {
	atraxa := atraxaOfOwn()
	m := spell(cardID(40), 1, "Murder", "{1}{B}{B}")
	m.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	item := protocol.StackItemView{ID: m.InstanceID, Kind: "spell", Controller: m.Controller, SourceCardID: m.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: atraxa.InstanceID}}}
	in := teferiMinusBoard(t, []viewOpt{withStack(m), withStackItems(item)}, atraxa)
	off := withConfig(func(c *heuristic.Config) { c.BounceTriggerSparesOwn = false })
	if on, was := valueOfMove(t, heuristic.New(), in, 2), valueOfMove(t, off, in, 2); on != was {
		t.Errorf("the doomed commander's pick is %.2f with the switch, %.2f without; want no change", on, was)
	}
}
