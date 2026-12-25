package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// planar_undeclared_removal_test.go is #8148, #8082's other half. #8082
// moved the sweeps planes declared on the card onto the rows that do
// them. These planar rows remove permanents and declared nothing at
// all, on the card or the row, so a held save carried answers_now false
// under them and smart auto-pass passed the window the board went away
// in:
//
//   - Terminus, End of the Line's "when you planeswalk here, each player
//     puts all creatures they control on the bottom of their deck";
//   - Morphic Tide's encounter, "each player shuffles all permanents they
//     own into their library".
//
// Both are declared as exile sweeps: indestructible and regeneration keep
// nothing on the battlefield, and nothing comes back.

var (
	planeTerminus8148 = effectstest.PlaneFixture{Oracle: "3d6eaa1e-8119-4576-a785-55216d9d127e", Name: "Terminus, End of the Line", TypeLine: "Plane — Atlanta"}
)

// answerRelic is a permanent whose one free activation declares
// `a` and nothing else, so its verdict is the window's match for `a`.
func answerRelic(g *game.Game, owner uuid.UUID, a game.Answers) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Relic (" + a.String() + ")", TypeLine: "Artifact",
		Owner: owner, Controller: owner,
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:   "Answer: " + a.String(),
			Purpose: game.Purpose{Answers: a},
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	})
}

// relicVerdicts is each relic's answers_now for `seat`.
func relicVerdicts(t *testing.T, g *game.Game, seat uuid.UUID, relics map[game.Answers]uuid.UUID) map[game.Answers]*bool {
	t.Helper()
	out := map[game.Answers]*bool{}
	moves := legal.EnumerateFor(g, seat)
	for a, id := range relics {
		found := false
		for _, m := range moves {
			if m.Source == id && m.Kind == legal.KindActivate {
				out[a], found = m.AnswersNow, true
			}
		}
		if !found {
			t.Fatalf("%s's relic offers no activation", a)
		}
	}
	return out
}

func isTrue(v *bool) bool { return v != nil && *v }

// giveRelics puts a protect, a survive and a sac_outlet relic and a 2/2
// under `seat`.
func giveRelics(g *game.Game, seat uuid.UUID) map[game.Answers]uuid.UUID {
	effectstest.B12Creature(g, seat, "Bear", "Creature — Bear", 2, 2)
	out := map[game.Answers]uuid.UUID{}
	for _, a := range []game.Answers{game.AnswerProtect, game.AnswerSurvive, game.AnswerSacOutlet} {
		out[a] = answerRelic(g, seat, a)
	}
	return out
}

// passToNextSeat passes once and checks the next seat holds priority over
// the one item from the plane.
func passToNextSeat(t *testing.T, g *game.Game, next uuid.UUID) {
	t.Helper()
	if len(g.StackMeta) != 1 {
		t.Fatalf("%d items on the stack, want the plane's trigger", len(g.StackMeta))
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if g.Seats[g.Turn.PriorityHolder].ID != next {
		t.Fatalf("priority is with seat %d, want the next seat", g.Turn.PriorityHolder)
	}
}

// Terminus puts every creature on the bottom of its owner's library: a
// phase-out or a sacrifice for value answers it, indestructible does not.
func TestTerminusPlaneswalkStopsYouForAProtectAnswer(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, planeTerminus8148)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	relics := giveRelics(g, opp)
	planeswalkToPlane(t, g, planeTerminus8148.Oracle)
	g.RunStateChecksForTest()
	passToNextSeat(t, g, opp)
	got := relicVerdicts(t, g, opp, relics)
	for _, a := range []game.Answers{game.AnswerProtect, game.AnswerSacOutlet} {
		if !isTrue(got[a]) {
			t.Errorf("%s under an opponent's Terminus: answers_now %s, want true", a, verdictString(got[a]))
		}
	}
	if isTrue(got[game.AnswerSurvive]) {
		t.Error("survive under Terminus's tuck: answers_now true, want false (indestructible saves nothing from it)")
	}
}

// Morphic Tide's encounter shuffles every permanent away.
func TestMorphicTideEncounterStopsYouForAProtectAnswer(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, phMorphicTide)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID
	relics := giveRelics(g, opp)
	planeswalkToPlane(t, g, phMorphicTide.Oracle)
	g.RunStateChecksForTest()
	passToNextSeat(t, g, opp)
	got := relicVerdicts(t, g, opp, relics)
	for _, a := range []game.Answers{game.AnswerProtect, game.AnswerSacOutlet} {
		if !isTrue(got[a]) {
			t.Errorf("%s under an opponent's Morphic Tide: answers_now %s, want true", a, verdictString(got[a]))
		}
	}
	if isTrue(got[game.AnswerSurvive]) {
		t.Error("survive under Morphic Tide's shuffle: answers_now true, want false")
	}
}

func verdictString(v *bool) string {
	if v == nil {
		return "none"
	}
	if *v {
		return "true"
	}
	return "false"
}
