package legal_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_window_counter_side_modes_test.go — #8074: a counterspell's
// other modes (Three Steps Ahead's token copy and "draw two, then
// discard", Spellgyre's surveil-and-draw, Supreme Will's and Confounding
// Riddle's look-at-four, Sublime Epiphany's copy and draw) declared no
// answers of their own, so a cast of only those modes took the card's
// `remove`, which keeps no verdict (Q1). Under an opponent's upkeep
// trigger, where no spell is on the stack to counter, the client stopped
// for it. Those modes now declare what they do: the draw and dig modes
// `value`, the copy modes `makes_blocker`. Such a cast passes under an
// opponent's trigger and still stops at the opponent's empty end step
// (#2877, #6860). A cast that picks a removal mode is unchanged.

const (
	oraclePhyrexianArenaCS   = "ee579a32-a048-4335-b966-231ba731cdea"
	oracleThreeStepsAheadCS  = "282dfeaa-6243-4f92-838a-5cb54fa85184"
	oracleSpellgyreCS        = "7db31623-5dea-4165-8593-fbac568bf5b4"
	oracleSupremeWillCS      = "75325029-e6f1-44af-88b2-53cc2b7233c0"
	oracleConfoundingRiddle  = "3df49c4d-a285-4826-824e-b742b0deed3a"
	oracleSublimeEpiphanyCS2 = "56148ae7-a9df-4771-8d53-d9ffb815c884"
)

type counterSideCard struct {
	card game.Card
	// removal are the modes that counter or remove: a cast that picks
	// one keeps the card's no-verdict class (Q1).
	removal []int
}

func counterSideCards() []counterSideCard {
	return []counterSideCard{
		{game.Card{Name: "Three Steps Ahead", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleThreeStepsAheadCS}, []int{0}},
		{game.Card{Name: "Spellgyre", TypeLine: "Instant", ManaCost: "{2}{U}{U}", OracleID: oracleSpellgyreCS}, []int{0}},
		{game.Card{Name: "Supreme Will", TypeLine: "Instant", ManaCost: "{2}{U}", OracleID: oracleSupremeWillCS}, []int{0}},
		{game.Card{Name: "Confounding Riddle", TypeLine: "Instant", ManaCost: "{2}{U}", OracleID: oracleConfoundingRiddle}, []int{1}},
		{game.Card{Name: "Sublime Epiphany", TypeLine: "Instant", ManaCost: "{4}{U}{U}", OracleID: oracleSublimeEpiphanyCS2}, []int{0, 1, 2}},
	}
}

// castModes is the modes a cast move picks.
func castModes(t *testing.T, m legal.Move) []int {
	t.Helper()
	var p struct {
		Modes []int `json:"modes"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatalf("%s: params: %v", m.Label, err)
	}
	return p.Modes
}

// sideOnly reports whether a cast picks none of the removal modes.
func sideOnly(modes, removal []int) bool {
	for _, i := range modes {
		if slices.Contains(removal, i) {
			return false
		}
	}
	return true
}

// checkSideModes asserts every cast of c that picks only side modes is
// passed by the client away from the end step (answers_now false, or no
// verdict on a value-only cast), and, at the end step, stops it (true,
// or no verdict on a value-only cast). It reports how many it checked.
func checkSideModes(t *testing.T, moves []legal.Move, c counterSideCard, id uuid.UUID, endStep bool) int {
	t.Helper()
	n := 0
	for _, m := range movesFrom(moves, id, legal.KindCast) {
		modes := castModes(t, m)
		if !sideOnly(modes, c.removal) {
			continue
		}
		n++
		switch {
		case m.AnswersNow == nil && m.ValueOnly:
		case m.AnswersNow != nil && *m.AnswersNow == endStep:
		default:
			t.Errorf("%s modes %v: answers_now %s, value_only %v; want %v or a value-only cast",
				c.card.Name, modes, verdictString(m.AnswersNow), m.ValueOnly, endStep)
		}
	}
	return n
}

func TestCounterspellSideModesUnderAnOpponentsUpkeepTrigger(t *testing.T) {
	arena := game.Card{Name: "Phyrexian Arena", TypeLine: "Enchantment", ManaCost: "{1}{B}{B}", OracleID: oraclePhyrexianArenaCS}
	for _, c := range counterSideCards() {
		t.Run(c.card.Name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			lands(b.g, b.seat, "Island", "Island", 10)
			id := handCard(b.seat, c.card)
			src := battlefieldCard(b.g, b.active, arena)
			b.pushKindTrigger(t, b.active, src, arena, "draw a card")
			givePriority(b.g, b.seat)
			// Sublime Epiphany's "counter target activated or triggered
			// ability" has the trigger to aim at, so every cast offered
			// here picks a removal mode and keeps its class.
			if n := checkSideModes(t, legal.EnumerateFor(b.g, b.seat.ID), c, id, false); n == 0 && c.card.Name != "Sublime Epiphany" {
				t.Fatalf("%s: no cast of its side modes offered", c.card.Name)
			}
		})
	}
}

func TestCounterspellSideModesAtAnOpponentsEndStep(t *testing.T) {
	for _, c := range counterSideCards() {
		t.Run(c.card.Name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			lands(b.g, b.seat, "Island", "Island", 10)
			id := handCard(b.seat, c.card)
			advanceTo(t, b.g, game.StepEnd)
			givePriority(b.g, b.seat)
			if n := checkSideModes(t, legal.EnumerateFor(b.g, b.seat.ID), c, id, true); n == 0 {
				t.Fatalf("%s: no cast of its side modes offered", c.card.Name)
			}
		})
	}
}
