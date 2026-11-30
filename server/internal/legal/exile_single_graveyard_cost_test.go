package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// exile_single_graveyard_cost_test.go — S82 #5458, Night Soil's "{1}, Exile
// two creature cards from a single graveyard": the enumerator offers a payment
// of two creature cards out of ONE graveyard (CR 601.2h, 602.2b), an
// opponent's before the seat's own, and none when no graveyard holds two.

const oracleNightSoil = "3165fe8f-52d7-40f7-bb14-8f4300a564e6"

func nightSoilBoard(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := newTable(t)
	seat := g.Seats[g.Turn.ActiveSeat]
	clearHand(seat)
	advanceTo(t, g, game.StepPrecombatMain)
	battlefieldCard(g, seat, basic("Forest", "Forest"))
	soil := battlefieldCard(g, seat, game.Card{
		Name: "Night Soil", TypeLine: "Enchantment", OracleID: oracleNightSoil, ManaCost: "{G}{G}",
	})
	return g, seat, soil
}

func TestNightSoilIsEnumeratedFromOneGraveyard(t *testing.T) {
	g, seat, soil := nightSoilBoard(t)
	var opp *game.Player
	for _, p := range g.Seats {
		if p.ID != seat.ID {
			opp = p
			break
		}
	}
	graveyardCard(seat, game.Card{Name: "Mine", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"})
	graveyardCard(opp, game.Card{Name: "Theirs", TypeLine: "Creature — Elf", ManaCost: "{G}"})
	if got := movesFrom(legal.EnumerateFor(g, seat.ID), soil, legal.KindActivate); len(got) != 0 {
		t.Fatalf("one creature card in each of two graveyards offered %v", labels(got))
	}

	graveyardCard(opp, game.Card{Name: "Theirs Too", TypeLine: "Creature — Wolf", ManaCost: "{1}{G}"})
	moves := legal.EnumerateFor(g, seat.ID)
	got := movesFrom(moves, soil, legal.KindActivate)
	if len(got) == 0 {
		t.Fatalf("two creature cards in an opponent's graveyard, but no activation: %v", labels(moves))
	}
	for _, m := range got {
		p := exileParamsOf(t, m)
		if len(p.ExileIDs) != 2 {
			t.Fatalf("exile_ids %v, want two", p.ExileIDs)
		}
		for _, id := range p.ExileIDs {
			c, ok := g.LookupCardForEffect(uuid.MustParse(id))
			if !ok || c.Owner != opp.ID {
				t.Errorf("exile_ids %v name a card outside the opponent's graveyard", p.ExileIDs)
			}
		}
	}
	dispatchAll(t, g, seat.ID, moves)
}
