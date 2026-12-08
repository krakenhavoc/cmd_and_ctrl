package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_counters_test.go — ADR 0009's amendment of 2026-10-30
// (#4734), slice 6's third batch: the catalog's plain counterspells. A
// counterspell declares remove on the precedent of Counterspell and
// Negate (sweep ruling 8 files stack removal there), and the enumerator
// reads a counter from its announcement whatever it declares, so no
// window changes. The batch takes cards whose printed text is a
// "Counter target … spell or ability" clause (with or without "unless
// its controller pays"), plus riders that answer nothing (draw, scry,
// mill or life loss for the countered spell's controller, untapping
// lands, a Blood token, or a token the opponent gets). Amass riders
// (Crush Dissent, Saruman's Trickery) and modal counters are left for
// later batches.

// TestCounterspellsDeclare pins every card of the batch.
func TestCounterspellsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Avoid Fate", game.AnswerRemove},
		{"Burnout", game.AnswerRemove},
		{"Cancel", game.AnswerRemove},
		{"Censor", game.AnswerRemove},
		{"Clash of Wills", game.AnswerRemove},
		{"Concerted Defense", game.AnswerRemove},
		{"Condescend", game.AnswerRemove},
		{"Convolute", game.AnswerRemove},
		{"Corrupted Resolve", game.AnswerRemove},
		{"Countermand", game.AnswerRemove},
		{"Countersquall", game.AnswerRemove},
		{"Countervailing Winds", game.AnswerRemove},
		{"Deny Entry", game.AnswerRemove},
		{"Deny the Witch", game.AnswerRemove},
		{"Didn't Say Please", game.AnswerRemove},
		{"Disallow", game.AnswerRemove},
		{"Discombobulate", game.AnswerRemove},
		{"Dismal Failure", game.AnswerRemove},
		{"Dismissive Denial", game.AnswerRemove},
		{"Dispel", game.AnswerRemove},
		{"Disrupt", game.AnswerRemove},
		{"Dovin's Veto", game.AnswerRemove},
		{"Dream Fracture", game.AnswerRemove},
		{"Essence Backlash", game.AnswerRemove},
		{"Essence Scatter", game.AnswerRemove},
		{"Exclude", game.AnswerRemove},
		{"Flash Counter", game.AnswerRemove},
		{"Flashfreeze", game.AnswerRemove},
		{"Flusterstorm", game.AnswerRemove},
		{"Force Spike", game.AnswerRemove},
		{"Frightful Delusion", game.AnswerRemove},
		{"Hisoka's Defiance", game.AnswerRemove},
		{"Ice Out", game.AnswerRemove},
		{"It'll Quench Ya!", game.AnswerRemove},
		{"Ixidor's Will", game.AnswerRemove},
		{"Jaded Response", game.AnswerRemove},
		{"Keep Safe", game.AnswerRemove},
		{"Last Word", game.AnswerRemove},
		{"Logic Knot", game.AnswerRemove},
		{"Lookout's Dispersal", game.AnswerRemove},
		{"Mana Leak", game.AnswerRemove},
		{"Mana Tithe", game.AnswerRemove},
		{"Mental Misstep", game.AnswerRemove},
		{"Metallic Rebuke", game.AnswerRemove},
		{"Mindstatic", game.AnswerRemove},
		{"Mindswipe", game.AnswerRemove},
		{"Miscalculation", game.AnswerRemove},
		{"Miscast", game.AnswerRemove},
		{"Molten Influence", game.AnswerRemove},
		{"Mystical Dispute", game.AnswerRemove},
		{"Neutralize", game.AnswerRemove},
		{"Nix", game.AnswerRemove},
		{"Not of This World", game.AnswerRemove},
		{"Oppressive Will", game.AnswerRemove},
		{"Override", game.AnswerRemove},
		{"Precise Redaction", game.AnswerRemove},
		{"Psychic Barrier", game.AnswerRemove},
		{"Psychic Strike", game.AnswerRemove},
		{"Quench", game.AnswerRemove},
		{"Rakshasa's Disdain", game.AnswerRemove},
		{"Rebuff the Wicked", game.AnswerRemove},
		{"Refute", game.AnswerRemove},
		{"Remove Soul", game.AnswerRemove},
		{"Rewind", game.AnswerRemove},
		{"Rune Snag", game.AnswerRemove},
		{"Rust", game.AnswerRemove},
		{"Saw It Coming", game.AnswerRemove},
		{"Scatter Arc", game.AnswerRemove},
		{"Scatter Ray", game.AnswerRemove},
		{"Spectral Interference", game.AnswerRemove},
		{"Spell Blast", game.AnswerRemove},
		{"Spell Burst", game.AnswerRemove},
		{"Spell Pierce", game.AnswerRemove},
		{"Spell Rupture", game.AnswerRemove},
		{"Spell Snare", game.AnswerRemove},
		{"Spell Snip", game.AnswerRemove},
		{"Spell Stutter", game.AnswerRemove},
		{"Spell Syphon", game.AnswerRemove},
		{"Squelch", game.AnswerRemove},
		{"Stern Scolding", game.AnswerRemove},
		{"Stifle", game.AnswerRemove},
		{"Strix Serenade", game.AnswerRemove},
		{"Suffocating Blast", game.AnswerRemove},
		{"Syphon Essence", game.AnswerRemove},
		{"Tale's End", game.AnswerRemove},
		{"Thassa's Rebuff", game.AnswerRemove},
		{"Thought Collapse", game.AnswerRemove},
		{"Thoughtbind", game.AnswerRemove},
		{"Turn Aside", game.AnswerRemove},
		{"Undermine", game.AnswerRemove},
		{"Unified Will", game.AnswerRemove},
		{"Unwind", game.AnswerRemove},
		{"Voidslime", game.AnswerRemove},
		{"Wizard's Retort", game.AnswerRemove},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
