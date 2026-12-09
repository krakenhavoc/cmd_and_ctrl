package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_counters_more_test.go — ADR 0009's amendment of
// 2026-10-30 (#4734), slice 6's thirteenth batch: the counterspells the
// first counter batch (answers_spells_counters_test.go) left out because
// they carry a condition, a kicker, an alternative cost, a mode or a
// rider it did not read. Each declares remove, as Counterspell does,
// plus the union of what its other modes or riders give (sweep ruling
// 4): a tap or a suspect is restrict, returning your own creatures to
// hand is survive, and a creature put onto the battlefield untapped or a
// token copy of a creature is makes_blocker. Sound the Trumpets' recruit
// is left out.

// TestConditionalCounterspellsDeclare pins every card of the batch.
func TestConditionalCounterspellsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Admiral's Order", game.AnswerRemove},
		{"Amazing Acrobatics", game.AnswerRemove | game.AnswerRestrict},
		{"Anticognition", game.AnswerRemove},
		{"Arcane Denial", game.AnswerRemove},
		{"Assimilate Essence", game.AnswerRemove},
		{"Bane's Contingency", game.AnswerRemove},
		{"Bind to Secrecy", game.AnswerRemove},
		{"Bring the Ending", game.AnswerRemove},
		{"Broken Ambitions", game.AnswerRemove},
		{"Circular Logic", game.AnswerRemove},
		{"Complicate", game.AnswerRemove},
		{"Confirm Suspicions", game.AnswerRemove},
		{"Counterflux", game.AnswerRemove},
		{"Countersculpt", game.AnswerRemove},
		{"Dash Hopes", game.AnswerRemove},
		{"Daze", game.AnswerRemove},
		{"Dazzling Denial", game.AnswerRemove},
		{"Dispelling Exhale", game.AnswerRemove},
		{"Disrupting Shoal", game.AnswerRemove},
		{"Disruption Protocol", game.AnswerRemove},
		{"Divert Disaster", game.AnswerRemove},
		{"Electrosiphon", game.AnswerRemove},
		{"Evasive Action", game.AnswerRemove},
		{"Foil", game.AnswerRemove},
		{"Force of Will", game.AnswerRemove},
		{"Geistlight Snare", game.AnswerRemove},
		{"Get Out", game.AnswerSurvive | game.AnswerRemove},
		{"Glorious Gale", game.AnswerRemove},
		{"Highly Illogical", game.AnswerRemove},
		{"Hinder", game.AnswerRemove},
		{"Hurl into History", game.AnswerRemove},
		{"Insidious Will", game.AnswerRemove},
		{"Interdict", game.AnswerRemove},
		{"Invasive Surgery", game.AnswerRemove},
		{"Jwari Disruption", game.AnswerRemove},
		{"Lapse of Certainty", game.AnswerRemove},
		{"Lay Bare", game.AnswerRemove},
		{"Lofty Denial", game.AnswerRemove},
		{"Long River's Pull", game.AnswerRemove},
		{"Make Disappear", game.AnswerRemove},
		{"Mana Sculpt", game.AnswerRemove},
		{"Muddle the Mixture", game.AnswerRemove},
		{"Obscura Charm", game.AnswerRemove},
		{"Ojutai's Command", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Out of Bounds", game.AnswerRemove},
		{"Overrule", game.AnswerRemove},
		{"Perplex", game.AnswerRemove},
		{"Prohibit", game.AnswerRemove},
		{"Psychic Trance", game.AnswerRemove},
		{"Quash", game.AnswerRemove},
		{"Reasonable Doubt", game.AnswerRemove | game.AnswerRestrict},
		{"Rites of Refusal", game.AnswerRemove},
		{"Riverwalk Technique", game.AnswerRemove},
		{"Scatter to the Winds", game.AnswerRemove},
		{"Scent of Brine", game.AnswerRemove},
		{"Sokka's Haiku", game.AnswerRemove},
		{"Spectral Denial", game.AnswerRemove},
		{"Spell Contortion", game.AnswerRemove},
		{"Spell Crumple", game.AnswerRemove},
		{"Spellgyre", game.AnswerRemove},
		{"Spider-Sense", game.AnswerRemove},
		{"Stoic Rebuttal", game.AnswerRemove},
		{"Stubborn Denial", game.AnswerRemove},
		{"Sublime Epiphany", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Teferi's Response", game.AnswerRemove},
		{"Test of Talents", game.AnswerRemove},
		{"Theorix Charm", game.AnswerRemove},
		{"Three Steps Ahead", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Unravel", game.AnswerRemove},
		{"Vex", game.AnswerRemove},
		{"Wash Away", game.AnswerRemove},
		{"Weave the Nightmare", game.AnswerRemove},
		{"Wild Unraveling", game.AnswerRemove},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
