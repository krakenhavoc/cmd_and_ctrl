package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// TestStripRowsDoNotMatchAnOpponentsWindows is #7112: Shadowspear's
// "Permanents your opponents control lose hexproof and indestructible"
// answers neither an opponent's spell nor its upkeep, so it carries no
// answers_now there (a value row has no stop of its own) and does not
// hold the smart auto-pass, as `restrict` did. The rows that share its
// text are declared alike.
func TestStripRowsDoNotMatchAnOpponentsWindows(t *testing.T) {
	strips := []struct{ name, typeLine, oracle string }{
		{"Shadowspear", "Legendary Artifact — Equipment", oracleShadowspear},
		{"Bonds of Mortality", "Enchantment", "d93ba2f2-bf9b-444b-adbb-3835662734e7"},
		{"Arcane Lighthouse", "Land", "30ac68e6-160a-41f9-9f0f-0e0eef383150"},
	}
	for _, card := range strips {
		for _, tc := range []struct {
			name string
			step game.Step
			seat int
			cast bool
		}{
			{"an opponent's upkeep", game.StepUpkeep, 3, false},
			{"an opponent's creature spell", game.StepPrecombatMain, 1, true},
		} {
			t.Run(card.name+", "+tc.name, func(t *testing.T) {
				b := newKindBoard(t, tc.seat, false)
				id := battlefieldCard(b.g, b.seat, game.Card{Name: card.name, TypeLine: card.typeLine, OracleID: card.oracle})
				for i := 0; i < 3; i++ {
					battlefieldCard(b.g, b.seat, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
				}
				advanceTo(t, b.g, tc.step)
				mana(b.g, b.seat, 4)
				if tc.cast {
					pushSpellAW(b.g, b.active, game.Card{Name: "Rampaging Baloths", TypeLine: "Creature — Beast", Power: 6, Toughness: 6})
				}
				givePriority(b.g, b.seat)
				moves := legal.EnumerateFor(b.g, b.seat.ID)
				wantVerdict(t, moves, card.name, id, legal.KindActivate, nil)
				// The restrict row beside it still matches both windows.
				wantVerdict(t, moves, "the restrict row", b.rows[game.AnswerRestrict], legal.KindActivate, verdict(true))
			})
		}
	}
}
