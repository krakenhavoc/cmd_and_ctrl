package protocol

import (
	"testing"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/bu" // Cayth, Famed Mechanist
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// modal_row_riders_view_test.go — #7041: Cayth, Famed Mechanist's
// "{2}, {T}: Choose one — populate; or proliferate" carries each
// bullet's keyword action on the wire, so the bot can price the row by
// its better bullet and choose it.

const caythOracle = "d18a014e-16a0-4641-9546-ff3729437eed"

func TestCaythRowCarriesItsBulletsRiders(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0].ID
	cayth := game.NewCard("Cayth, Famed Mechanist", me)
	cayth.TypeLine = "Legendary Creature — Dwarf Artificer"
	cayth.OracleID = caythOracle
	cayth.ManaCost = "{1}{U}{R}{W}"
	cayth.Controller = me
	g.Battlefield.PushTop(cayth)

	c := conditionCardView(t, g, cayth.InstanceID)
	var row *ActivatedAbilityView
	for i := range c.ActivatedAbilities {
		if c.ActivatedAbilities[i].Modes != nil {
			row = &c.ActivatedAbilities[i]
		}
	}
	if row == nil {
		t.Fatalf("no modal row: %+v", c.ActivatedAbilities)
	}
	if n := len(row.Modes.Options); n != 2 {
		t.Fatalf("%d bullets, want 2", n)
	}
	pop, prol := row.Modes.Options[0].Purpose, row.Modes.Options[1].Purpose
	if pop == nil || pop.Populate != 1 || pop.Proliferate != 0 {
		t.Errorf("populate bullet purpose %+v, want populate 1", pop)
	}
	if prol == nil || prol.Proliferate != 1 || prol.Populate != 0 {
		t.Errorf("proliferate bullet purpose %+v, want proliferate 1", prol)
	}
}
