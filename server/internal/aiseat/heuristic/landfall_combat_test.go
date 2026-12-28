package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_combat_test.go — #8300, Config.LandfallCombatPayoffFirst
// (landfall_combat.go): judged117's seed 11710103, round 9, played two
// lands before Moraug, Fury of Akoum, and lost both landfall combats.

// moraug is Moraug's shape: a {4}{R}{R} 6/6 whose landfall row adds a
// combat phase that untaps every creature its controller controls.
func moraug(id string, controller int, landfall bool) protocol.CardView {
	c := creature(id, controller, "Moraug, Fury of Akoum", 6, 6)
	c.TypeLine, c.ManaCost = "Legendary Creature — Minotaur Warrior", "{4}{R}{R}"
	c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{
		Kind: "triggered", Label: "Moraug, Fury of Akoum — additional combat phase, untap all creatures you control",
		Landfall: landfall,
		Purpose:  &protocol.PurposeView{ExtraCombat: 1, ExtraCombatAttackers: "untapped"},
	})
	return c
}

func TestLandfallCombatPayoffIsCastBeforeTheLand(t *testing.T) {
	for _, step := range []string{"precombat_main", "postcombat_main"} {
		t.Run(step, func(t *testing.T) {
			in := payoffBeforeLand(t, 6, moraug(cardID(22), 0, true))
			in.View.Turn.Step = step
			off := withConfig(func(c *heuristic.Config) { c.LandfallCombatPayoffFirst = false })
			if d := decide(t, off, in); in.Moves[d.Index].Kind != legal.KindLand {
				t.Fatalf("back-out chose %q (%s); want it to reproduce the land before Moraug", chose(t, in, d), d.Reason)
			}
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != "Cast Moraug, Fury of Akoum" {
				t.Errorf("chose %q (%s); want Moraug cast before the land", got, d.Reason)
			}
		})
	}
}

// A row the server does not mark as landfall (an attack trigger that adds
// a combat, Hellkite Charger's shape) is no landfall payoff.
func TestExtraCombatRowThatIsNotLandfallKeepsTheLandFirst(t *testing.T) {
	in := payoffBeforeLand(t, 6, moraug(cardID(22), 0, false))
	d := decide(t, heuristic.New(), in)
	if in.Moves[d.Index].Kind != legal.KindLand {
		t.Errorf("chose %q (%s); want the land first, the row is no landfall row", chose(t, in, d), d.Reason)
	}
}

// The usual guard still holds: Moraug first must not leave the turn's
// biggest other cast unpaid.
func TestLandfallCombatPayoffKeepsTheBiggestCast(t *testing.T) {
	big := creature(cardID(23), 0, "Seven Drop", 7, 7)
	big.TypeLine, big.ManaCost = "Creature — Giant", "{6}{R}"
	in := payoffBeforeLand(t, 7, moraug(cardID(22), 0, true), big)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == "Cast Moraug, Fury of Akoum" {
		t.Errorf("chose %q (%s); want the land or the seven-drop, Moraug first leaves two of eight mana", got, d.Reason)
	}
}
