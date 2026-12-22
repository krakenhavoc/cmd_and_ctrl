package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_engine_test.go is #6696's Config.PriceEdictEngines: a counter at
// an opponent's Grave Pact is priced by the creatures its edicts take
// from the bot, not by the enchantment's body.

func noEdictEngines() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceEdictEngines = false
	return heuristic.NewWithConfig(c)
}

// gravePactTable is judged-048b60bb-2057-s2's shape: seat 1 casts Grave
// Pact with `fodder` creature tokens of its own, the bot holds Force of
// Negation and a blue card to pitch with no mana up, and has three 4/4s.
func gravePactTable(t *testing.T, fodder int) aiseat.Input {
	t.Helper()
	remove := []string{"remove"}
	pact := enchantment(cardID(30), 1, "Grave Pact", "{1}{B}{B}{B}")
	pact.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Each other player sacrifices a creature",
		Purpose: &protocol.PurposeView{DeathPayoff: true, Answers: &remove}}}
	board := []protocol.CardView{
		creature(cardID(40), 0, "Fractal", 4, 4), creature(cardID(41), 0, "Fractal", 4, 4), creature(cardID(42), 0, "Fractal", 4, 4),
	}
	for i := 0; i < fodder; i++ {
		board = append(board, asToken(creature(cardID(900+i), 1, "Soldier", 1, 1)))
	}
	force := spell(cardID(2), 0, "Force of Negation", "{1}{U}{U}")
	pitched := spell(cardID(3), 0, "Mana Drain", "{U}{U}")
	item := protocol.StackItemView{ID: "item-" + pact.InstanceID, Kind: "spell", Controller: pact.Controller, SourceCardID: pact.InstanceID}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(force, pitched)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(board...),
		withStack(pact), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
	)
	pitch := legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Force it", Source: uuid.MustParse(force.InstanceID),
		Params: mustJSON(t, map[string]any{
			"instance_id": force.InstanceID, "from_zone": "hand", "alternative_cost": "pitch",
			"alt_cost_ids": []string{pitched.InstanceID}, "targets": []map[string]string{cardTarget(pact.InstanceID)},
		}),
	}
	return input(0, v, passMove(0), pitch)
}

// With a token army behind it Grave Pact takes the bot's three 4/4s, so
// the pitched Force of Negation is worth its two cards. Without the price
// the enchantment was a utility body under the pitch's reserve, and the
// bot passed.
func TestForceOfNegationCountersAFedGravePact(t *testing.T) {
	in := gravePactTable(t, 6)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Force it" {
		t.Fatalf("Grave Pact with six tokens behind it: the heuristic chose %q, want the counter", got)
	}
	if got := chose(t, in, decide(t, noEdictEngines(), in)); got != "Pass priority" {
		t.Errorf("with PriceEdictEngines off it chose %q, want the pass that was the miss", got)
	}
}

// A Grave Pact whose caster has no creature to die makes no edicts yet:
// the two cards are kept.
func TestForceOfNegationKeepsItsCardsOffAnUnfedGravePact(t *testing.T) {
	in := gravePactTable(t, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("Grave Pact with no creature behind it: the heuristic chose %q, want to keep both cards", got)
	}
}
