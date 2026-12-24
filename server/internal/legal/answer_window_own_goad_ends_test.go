package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_own_goad_ends_test.go — #7891. A goad card that goads
// every player's creatures (Agitator Ant) schedules the legacy "goad — the
// goad ends" delayed trigger for its controller's next upkeep, with the
// controller's own goaded creatures riding as its Targets. #7228 made an
// opponent's such trigger match nothing; the seat's own one still read as
// a trigger aimed at its creature, so a move that can target it (Siren
// Stormtamer's "counter target spell or ability that targets you or a
// creature you control", Strionic Resonator's copy) carried answers_now
// true and held the own-stack carve-out at the seat's own upkeep. The
// trigger ends nothing in this binary and its payload is no target
// (CR 115.1), so countering or copying it changes nothing: it is no play
// the trigger would change or lose (#6999). A delayed trigger with another
// body keeps the match.

const oracleSirenStormtamerOT = "59c7496b-19a2-478b-b28f-6f153c2458ae"

// ownGoadEndsBoard is the active seat in its upkeep with Siren
// Stormtamer, Strionic Resonator, a creature and lands, and its own
// delayed trigger with `body` on the stack listing that creature.
func ownGoadEndsBoard(t *testing.T, body string) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := newTable(t)
	for _, p := range g.Seats {
		clearHand(p)
	}
	me := g.Seats[g.Turn.ActiveSeat]
	advanceTo(t, g, game.StepUpkeep)
	tamer := battlefieldCard(g, me, game.Card{Name: "Siren Stormtamer", TypeLine: "Creature — Siren Pirate", OracleID: oracleSirenStormtamerOT, Power: 1, Toughness: 1})
	res := battlefieldCard(g, me, game.Card{Name: "Strionic Resonator", TypeLine: "Artifact", OracleID: oracleStrionicResonatorOT})
	bear := battlefieldCard(g, me, creature("Goaded Bear", "{1}{G}", 2, 2))
	lands(g, me, "Island", "Island", 3)
	pushDelayedAW(g, me, "goad — the goad ends", body, bear)
	var trig uuid.UUID
	g.WithWriteLock(func() {
		for id, it := range g.StackMeta {
			if it != nil && it.Controller == me.ID {
				trig = id
			}
		}
	})
	givePriority(g, me)
	return g, me, tamer, res, trig
}

// verdictsAt is every move of `kind` from `source` that names `item`.
func verdictsAt(t *testing.T, moves []legal.Move, source, item uuid.UUID, kind legal.Kind) []legal.Move {
	t.Helper()
	var out []legal.Move
	for _, m := range movesFrom(moves, source, kind) {
		if paramsName(m, item) {
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		t.Fatalf("no %s move from %s names %s: %v", kind, source, item, labels(moves))
	}
	return out
}

func TestAnswersNowOwnGoadEndsTriggerIsNoPlay(t *testing.T) {
	g, me, tamer, res, trig := ownGoadEndsBoard(t, game.GoadEndsBody)
	moves := legal.EnumerateFor(g, me.ID)
	for _, c := range []struct {
		name   string
		source uuid.UUID
	}{{"Siren Stormtamer's counter", tamer}, {"Strionic Resonator's copy", res}} {
		for _, m := range verdictsAt(t, moves, c.source, trig, legal.KindActivate) {
			if m.AnswersNow != nil && *m.AnswersNow {
				t.Errorf("%s at your own goad-ends trigger: answers_now true, want no match (%s)", c.name, m.Label)
			}
		}
	}
}

func TestAnswersNowOwnOtherDelayedTriggerKeepsTheMatch(t *testing.T) {
	g, me, tamer, _, trig := ownGoadEndsBoard(t, "test/other-delayed")
	moves := legal.EnumerateFor(g, me.ID)
	for _, m := range verdictsAt(t, moves, tamer, trig, legal.KindActivate) {
		if verdictString(m.AnswersNow) != "true" {
			t.Errorf("Siren Stormtamer at your own other delayed trigger aimed at your creature: answers_now %s, want true (%s)", verdictString(m.AnswersNow), m.Label)
		}
	}
}
