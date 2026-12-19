package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plus_minus_x_test.go is #6809's Config.PricePlusMinusX: Chatterfang,
// Squirrel General's "{B}, Sacrifice X Squirrels: Target creature gets
// +X/-X until end of turn." priced by whether X kills the pick.

const chatterfangRow = "{B}, Sacrifice X Squirrels: Target creature gets +X/-X until end of turn."

// chatterfangWindow is the bot's main phase with Chatterfang, three
// Squirrel tokens and an opponent's `victim`; the moves are pass and the
// row at each X from 1 to 3 at the victim, sacrificing that many tokens.
func chatterfangWindow(t *testing.T, victim protocol.CardView) aiseat.Input {
	t.Helper()
	cf := creature(cardID(1), 0, "Chatterfang, Squirrel General", 3, 3)
	cf.TypeLine = "Legendary Creature — Squirrel Warrior"
	cf.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: chatterfangRow, ManaCost: "{B}",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, UntilEndOfTurn: "benefit"}}},
	}}
	bf := []protocol.CardView{cf, victim}
	var squirrels []string
	for i := range 3 {
		s := creature(cardID(10+i), 0, "Squirrel", 1, 1, tokenOpt, func(c *protocol.CardView) { c.TypeLine = "Token Creature — Squirrel" })
		bf = append(bf, s)
		squirrels = append(squirrels, s.InstanceID)
	}
	for i := range 5 {
		bf = append(bf, land(cardID(20+i), 0, func(c *protocol.CardView) { c.Name = "Swamp"; c.ManaAbilities[0].Produced = "{B}" }))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(bf...),
		withTurn(8, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0)}
	for x := 1; x <= 3; x++ {
		moves = append(moves, legal.Move{
			Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
			Label:  fmt.Sprintf("Chatterfang: X=%d at %s", x, victim.Name),
			Source: uuid.MustParse(cf.InstanceID),
			Params: mustJSON(t, map[string]any{
				"source_card_id": cf.InstanceID, "ability_index": 0, "x_value": x,
				"sacrifice_ids": squirrels[:x],
				"targets":       []map[string]any{{"kind": "card", "id": victim.InstanceID, "slot": 0}},
			}),
		})
	}
	return input(0, v, moves...)
}

func noPlusMinusX() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PricePlusMinusX = false
	return heuristic.NewWithConfig(c)
}

// Two Squirrel tokens kill an opponent's 3/2 engine.
func TestChatterfangKillsWithItsSquirrels(t *testing.T) {
	victim := creature(cardID(5), 1, "Ruthless Engine", 3, 2, func(c *protocol.CardView) { c.ManaCost = "{3}{B}" })
	in := chatterfangWindow(t, victim)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Chatterfang: X=2 at Ruthless Engine" {
		t.Errorf("the heuristic chose %q, want two Squirrels for the 3/2", got)
	}
	if got := chose(t, in, decide(t, noPlusMinusX(), in)); got != "Pass priority" {
		t.Errorf("with PricePlusMinusX off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Three Squirrels do not kill a 6/6: nothing to gain.
func TestChatterfangKeepsItsSquirrelsAgainstABigCreature(t *testing.T) {
	victim := creature(cardID(5), 1, "Big Wurm", 6, 6, func(c *protocol.CardView) { c.ManaCost = "{4}{G}{G}" })
	in := chatterfangWindow(t, victim)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q against a 6/6, want a pass", got)
	}
}
