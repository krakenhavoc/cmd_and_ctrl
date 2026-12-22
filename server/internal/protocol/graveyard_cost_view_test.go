package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_cost_view_test.go — #7322. A graveyard instant or sorcery
// that prints its own cost modifier carries what it costs on this board
// (Blasphemous Act, {1} less per creature); one that prints none carries
// nothing, and neither does a card in a hand.
func TestGraveyardSpellCarriesItsCostOnBoard(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	const blasphemousAct = "7a2484a9-04fd-41a0-8224-610c1c07ed10"
	seen := map[uuid.UUID]bool{me.ID: true, them.ID: true}

	act := game.NewCard("Blasphemous Act", them.ID)
	act.TypeLine = "Sorcery"
	act.ManaCost = "{8}{R}"
	act.OracleID = blasphemousAct
	act.KnownBy = seen
	plain := game.NewCard("Lightning Bolt", them.ID)
	plain.TypeLine = "Instant"
	plain.ManaCost = "{R}"
	plain.KnownBy = seen
	g.WithWriteLock(func() {
		them.Graveyard.PushTop(act)
		them.Graveyard.PushTop(plain)
		for range 6 {
			g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
		}
	})

	for _, seat := range []uuid.UUID{me.ID, them.ID} {
		v := ViewOfGameFor(g, seat.String())
		var ac, pc *CardView
		for i := range v.Seats[1].Graveyard.Cards {
			switch c := &v.Seats[1].Graveyard.Cards[i]; c.InstanceID {
			case act.InstanceID.String():
				ac = c
			case plain.InstanceID.String():
				pc = c
			}
		}
		if ac == nil || pc == nil {
			t.Fatalf("seat %s: graveyard view is missing a card", seat)
		}
		if ac.CostOnBoard != "{2}{R}" {
			t.Errorf("seat %s: Blasphemous Act with six creatures out has cost_on_board %q, want {2}{R}", seat, ac.CostOnBoard)
		}
		if pc.CostOnBoard != "" {
			t.Errorf("seat %s: a graveyard spell with no modifier of its own carries cost_on_board %q", seat, pc.CostOnBoard)
		}
	}
}
