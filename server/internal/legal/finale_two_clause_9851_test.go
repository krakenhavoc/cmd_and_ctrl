package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// finale_two_clause_9851_test.go — #9851. Finale of Promise has two "up
// to one target" clauses, an instant and a sorcery, each with mana value X
// or less. With one of each in the graveyard the move list must offer the
// cast with both targets, one per clause, and the engine must accept it.

const oracleFinaleOfPromise = "d6fafb50-9531-4fbf-bb1e-ebb4dd39281c"

func graveyardSpell(p *game.Player, name, typeLine, cost string) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID}
	p.Graveyard.PushTop(c)
	return c.InstanceID
}

func TestFinaleOfPromiseIsOfferedWithBothItsTargets(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	card := handCard(active, game.Card{
		Name: "Finale of Promise", TypeLine: "Sorcery",
		ManaCost: "{X}{R}{R}", OracleID: oracleFinaleOfPromise,
	})
	for i := 0; i < 3; i++ {
		battlefieldCard(g, active, basic("Mountain", "Mountain"))
	}
	for i := 0; i < 2; i++ {
		battlefieldCard(g, active, basic("Forest", "Forest"))
	}
	instant := graveyardSpell(active, "Abrade", "Instant", "{1}{R}")
	sorcery := graveyardSpell(active, "Thrill of Possibility", "Sorcery", "{1}{R}")
	advanceTo(t, g, game.StepPrecombatMain)

	moves := legal.EnumerateFor(g, active.ID)
	casts := castMovesFor(moves, card)
	if len(casts) == 0 {
		t.Fatalf("Finale of Promise is castable off five lands: %v", labels(moves))
	}
	var both *legal.Move
	for i, m := range casts {
		x, ids := castTargetIDs(t, m)
		if len(ids) == 2 && ids[0] != ids[1] && x >= 2 {
			seen := map[uuid.UUID]bool{ids[0]: true, ids[1]: true}
			if seen[instant] && seen[sorcery] {
				both = &casts[i]
			}
		}
	}
	if both == nil {
		var got []string
		for _, m := range casts {
			got = append(got, m.Label)
		}
		t.Fatalf("no cast targets both the instant and the sorcery; offered %q", got)
	}
	dispatchOne(t, g, active.ID, *both)
}

// The window #9851 was filed from (seed 283203, otc, turn 6): Abrade and
// Thrill of Possibility are both instants, so no set holds a sorcery, and
// each is offered alone. The enumerator was right; the cast that targets
// both needs an instant and a sorcery.
func TestFinaleOfPromiseOffersNoPairOfTwoInstants(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	card := handCard(active, game.Card{
		Name: "Finale of Promise", TypeLine: "Sorcery",
		ManaCost: "{X}{R}{R}", OracleID: oracleFinaleOfPromise,
	})
	for i := 0; i < 3; i++ {
		battlefieldCard(g, active, basic("Mountain", "Mountain"))
	}
	for i := 0; i < 2; i++ {
		battlefieldCard(g, active, basic("Forest", "Forest"))
	}
	abrade := game.Card{InstanceID: uuid.New(), Name: "Abrade", TypeLine: "Instant", ManaCost: "{1}{R}",
		OracleID: "f9db72dc-9a5b-48a4-a86e-7464d9a2166a", Owner: active.ID, Controller: active.ID}
	thrill := game.Card{InstanceID: uuid.New(), Name: "Thrill of Possibility", TypeLine: "Instant", ManaCost: "{1}{R}",
		OracleID: "1cb0610b-a731-42c2-b93f-0a29f63cebf4", Owner: active.ID, Controller: active.ID}
	active.Graveyard.PushTop(abrade)
	active.Graveyard.PushTop(thrill)
	advanceTo(t, g, game.StepPrecombatMain)

	singles := map[uuid.UUID]bool{}
	for _, m := range castMovesFor(legal.EnumerateFor(g, active.ID), card) {
		_, ids := castTargetIDs(t, m)
		if len(ids) > 1 {
			t.Errorf("%q targets two instants; one clause takes a sorcery", m.Label)
		}
		if len(ids) == 1 {
			singles[ids[0]] = true
		}
	}
	if !singles[abrade.InstanceID] || !singles[thrill.InstanceID] {
		t.Errorf("each instant should be offered alone; got %v", singles)
	}
}
