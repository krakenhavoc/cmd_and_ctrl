package testsu

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// unexplained_absence_clause_budget_test.go is #10451: a later "up to one"
// clause's picks must survive the expansion budget.
//
// Unexplained Absence has one "up to one" clause per seat, the caster's own
// first. With a dozen permanents of the caster's own, that clause's picks
// (none, then each of them) were already the budget of 12, and the
// round-robin gave every one of those prefixes the next clause's empty pick
// first. So no move ever named another player's permanent: in seed 20400502
// the bot exiled its own Ancient Stone Idol and none of the opponent's.

const absenceOracle = "71faaee5-70ff-449c-85c8-560eb189a0a7"

func TestUnexplainedAbsenceOffersTheNextPlayersPickPastTheBudget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for i := range 14 {
		effectstest.B12Creature(g, me.ID, "My Bear "+strconv.Itoa(i), "Creature — Bear", 2, 2)
	}
	theirs := effectstest.B12Creature(g, next.ID, "Their Dragon", "Creature — Dragon", 6, 6)
	var card uuid.UUID
	g.WithWriteLock(func() {
		card = effectstest.PushCatalogHandCard(me, "Unexplained Absence", "Instant", absenceOracle)
	})
	effectstest.FloatForTest(g, me, "CCCW")

	casts, naming := 0, 0
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type != legal.TypeCastSpell || m.Source != card {
			continue
		}
		casts++
		var p struct {
			Targets []game.TargetRef `json:"targets"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatalf("params: %v", err)
		}
		for _, r := range p.Targets {
			if r.ID == theirs {
				naming++
			}
		}
	}
	if casts == 0 {
		t.Fatal("Unexplained Absence was not offered")
	}
	if naming == 0 {
		t.Fatalf("none of the %d casts names the next player's only permanent", casts)
	}
}
