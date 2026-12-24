package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// end_step_tap_test.go — #7542 (owner decision, Ian, 2026-12-23). At the
// empty end step of the player whose turn comes just before yours, an
// untargeted {T} activation that doesn't sacrifice its source answers
// now: Thermo-Alchemist and Hangarback Walker match there, Mind Stone's
// "{1}, {T}, Sacrifice" does not, and no other opponent's end step
// matches.

const (
	oracleThermoAlchemistET = "228fbae1-423e-461d-b8c3-55786938a3cb"
	oracleHangarbackET      = "dde55256-5259-44e7-a267-fca45a7f0d04"
	oracleMindStoneET       = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
)

// endStepTapBoard is seats3376's table on `active`'s turn, at its end
// step with the stack empty and Claude holding priority, with Claude's
// Thermo-Alchemist, Hangarback Walker (one counter) and Mind Stone and
// two Islands. Seat order is Bot 1, Claude, krakenhavoc, Slysloth, so
// Bot 1's end step is the one just before Claude's turn.
func endStepTapBoard(t *testing.T, active string) (g *game.Game, me *game.Player, thermo, hangar, stone uuid.UUID) {
	t.Helper()
	tb := newTable3376(t, active)
	g, me = tb.g, tb.claude
	thermo = battlefieldCard(g, me, game.Card{Name: "Thermo-Alchemist", TypeLine: "Creature — Human Shaman",
		ManaCost: "{1}{R}", Power: 0, Toughness: 3, OracleID: oracleThermoAlchemistET, Keywords: []string{"defender"}})
	hangar = battlefieldCard(g, me, game.Card{Name: "Hangarback Walker", TypeLine: "Artifact Creature — Construct",
		ManaCost: "{X}{X}", OracleID: oracleHangarbackET, Counters: map[string]int{game.CounterPlusOne: 1}})
	stone = battlefieldCard(g, me, game.Card{Name: "Mind Stone", TypeLine: "Artifact", ManaCost: "{2}", OracleID: oracleMindStoneET})
	lands(g, me, "Island", "Island", 2)
	advanceTo(t, g, game.StepEnd)
	givePriority(g, me)
	return g, me, thermo, hangar, stone
}

// activateVerdict is the verdict every activation from source carries;
// it fails the test when there is none or they disagree.
func activateVerdict(t *testing.T, moves []legal.Move, name string, source uuid.UUID) string {
	t.Helper()
	got := movesFrom(moves, source, legal.KindActivate)
	if len(got) == 0 {
		t.Fatalf("%s offers no activation: %v", name, labels(moves))
	}
	v := verdictString(got[0].AnswersNow)
	for _, m := range got[1:] {
		if s := verdictString(m.AnswersNow); s != v {
			t.Fatalf("%s: activations disagree, %s and %s", name, v, s)
		}
	}
	return v
}

func TestAnswersNowTapAbilityAtTheEndStepBeforeYourTurn(t *testing.T) {
	g, me, thermo, hangar, stone := endStepTapBoard(t, "Bot 1")
	moves := legal.EnumerateFor(g, me.ID)
	for _, c := range []struct {
		name string
		id   uuid.UUID
		want string
	}{
		{"Thermo-Alchemist", thermo, "true"},
		{"Hangarback Walker", hangar, "true"},
		// "{1}, {T}, Sacrifice Mind Stone: Draw a card" gives up its source.
		{"Mind Stone", stone, "absent"},
	} {
		if got := activateVerdict(t, moves, c.name, c.id); got != c.want {
			t.Errorf("%s at the end step before your turn: answers_now %s, want %s", c.name, got, c.want)
		}
	}
}

// TestAnswersNowTapAbilityNotAtAnotherOpponentsEndStep: krakenhavoc's
// turn is followed by Slysloth's, so the {T} rows keep the verdict they
// had (#2853: untargeted value is no stop by default).
func TestAnswersNowTapAbilityNotAtAnotherOpponentsEndStep(t *testing.T) {
	g, me, thermo, hangar, _ := endStepTapBoard(t, "krakenhavoc")
	moves := legal.EnumerateFor(g, me.ID)
	if got := activateVerdict(t, moves, "Thermo-Alchemist", thermo); got == "true" {
		t.Errorf("Thermo-Alchemist at an end step two turns before yours: answers_now true, want no match")
	}
	if got := activateVerdict(t, moves, "Hangarback Walker", hangar); got == "true" {
		t.Errorf("Hangarback Walker at an end step two turns before yours: answers_now true, want no match")
	}
}

// TestAnswersNowTapAbilityNotWithTheStackFull: the rule is the empty end
// step's; an opponent's harmless item on the stack is another window.
func TestAnswersNowTapAbilityNotWithAnItemOnTheStack(t *testing.T) {
	g, me, thermo, _, _ := endStepTapBoard(t, "Bot 1")
	pushSpellAW(g, g.Seats[g.Turn.ActiveSeat], game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear",
		ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	givePriority(g, me)
	if got := activateVerdict(t, legal.EnumerateFor(g, me.ID), "Thermo-Alchemist", thermo); got == "true" {
		t.Errorf("Thermo-Alchemist over an opponent's creature spell: answers_now true, want no match")
	}
}
