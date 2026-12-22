package protocol

import (
	"testing"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/b" // Bident of Thassa
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// forced_attack_view_test.go — #7041: Bident of Thassa's "{1}{U}, {T}:
// Creatures your opponents control attack this turn if able" carries
// forces_opponents_attack on the wire, so the bot can tell when it does
// something.

const bidentOracle = "e1afaef7-9fa3-4662-a95f-adfb0da9fd11"

func TestBidentRowDeclaresItsForcedAttack(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0].ID
	bident := game.NewCard("Bident of Thassa", me)
	bident.TypeLine = "Legendary Enchantment Artifact"
	bident.OracleID = bidentOracle
	bident.ManaCost = "{2}{U}{U}"
	bident.Controller = me
	g.Battlefield.PushTop(bident)

	c := conditionCardView(t, g, bident.InstanceID)
	if len(c.ActivatedAbilities) != 1 {
		t.Fatalf("activated rows %+v, want Bident's one", c.ActivatedAbilities)
	}
	if pp := c.ActivatedAbilities[0].Purpose; pp == nil || !pp.ForcesOpponentsAttack {
		t.Errorf("Bident's row purpose %+v, want forces_opponents_attack", pp)
	}
}
