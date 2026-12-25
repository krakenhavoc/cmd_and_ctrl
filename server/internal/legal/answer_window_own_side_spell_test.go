package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestAnswersNowOpponentSavesItsOwnThings is #7375 (the owner's decision
// of 2026-12-23): an opponent's untargeted instant or sorcery whose
// chosen modes declare only kinds that help its own controller's things
// can't reach you, so no saving row matches it. An undeclared spell, one
// with an undeclared mode's effect, and a sweep that reaches you still do.
const oracleBanishIntoFableOS = "1f18e63d-ab1f-426c-afd5-ce89433394ca"

func TestAnswersNowOpponentSavesItsOwnThings(t *testing.T) {
	akroma := game.Card{Name: "Akroma's Will", TypeLine: "Instant", ManaCost: "{3}{W}", OracleID: "fd949f82-fc10-4e37-8aa9-6c7569fe3c55"}
	for _, c := range []struct {
		card  game.Card
		modes []int
		want  game.Answers
	}{
		{game.Card{Name: "Flawless Maneuver", TypeLine: "Instant", ManaCost: "{2}{W}", OracleID: oracleFlawlessManvr}, nil, onSpell},
		{game.Card{Name: "Heroic Intervention", TypeLine: "Instant", ManaCost: "{1}{G}", OracleID: "24882fa2-3fe9-4c1b-aa3d-0e6488b9db27"}, nil, onSpell},
		{game.Card{Name: "Inspiring Call", TypeLine: "Instant", ManaCost: "{2}{G}", OracleID: "9b9a10ff-5a5d-4df8-88aa-18d84ff9117c"}, nil, onSpell},
		{akroma, []int{0}, onSpell},
		{akroma, []int{0, 1}, onSpell},
		// #7944: a token instant only makes its caster's blockers.
		{game.Card{Name: "Secure the Wastes", TypeLine: "Instant", ManaCost: "{X}{W}", OracleID: "b2347910-d6c6-4681-8316-7ef27056485c"}, nil, onSpell},
		// A token spell that also removes still reaches you (Banish into Fable).
		{game.Card{Name: "Banish into Fable", TypeLine: "Instant", ManaCost: "{4}{W}{U}", OracleID: oracleBanishIntoFableOS}, nil, saving | onSpell},
		{game.Card{Name: "Mystery Instant", TypeLine: "Instant", ManaCost: "{2}{W}"}, nil, saving | onSpell},
		{game.Card{Name: "Day of Judgment", TypeLine: "Sorcery", ManaCost: "{2}{W}{W}", OracleID: "d057289d-5e28-43d5-8ff3-4a1bc723477d"}, nil, saving&^(game.AnswerPump|game.AnswerPrevent) | onSpell}, // #8281
	} {
		t.Run(c.card.Name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			id := pushSpellAW(b.g, b.active, c.card)
			b.g.WithWriteLock(func() { b.g.StackMeta[id].Modes = c.modes })
			givePriority(b.g, b.seat)
			b.check(t, c.want)
		})
	}
}
