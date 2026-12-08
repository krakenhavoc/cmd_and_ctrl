package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_value_test.go — ADR 0009's amendment of 2026-10-30
// (#4734), slice 6's eighth batch: the catalog's instants that answer
// nothing. Draw, loot, scry, surveil, mill, a tutor to hand or library,
// regrowth from your own graveyard, a basic land onto the battlefield,
// a ritual, and life gain declare value, as Opt and Frantic Search do
// (#2877). A value cast carries value_only, so smart autopass does not
// stop for it on an opponent's spell; it still does in combat and at an
// opponent's end step. Chord of Calling puts a creature onto the
// battlefield untapped, so it declares makes_blocker instead (sweep
// ruling 7). Whir of Invention, which can fetch any artifact, is left
// out.

// TestValueInstantsDeclare pins every card of the batch.
func TestValueInstantsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Angel's Mercy", game.AnswerValue},
		{"Anticipate", game.AnswerValue},
		{"Arcane Epiphany", game.AnswerValue},
		{"Argivian Find", game.AnswerValue},
		{"Auroral Procession", game.AnswerValue},
		{"Behold the Multiverse", game.AnswerValue},
		{"Blessed Wine", game.AnswerValue},
		{"Blossoming Wreath", game.AnswerValue},
		{"Brain Freeze", game.AnswerValue},
		{"Chord of Calling", game.AnswerMakesBlocker},
		{"Consider", game.AnswerValue},
		{"Curate", game.AnswerValue},
		{"Dark Ritual", game.AnswerValue},
		{"Deduce", game.AnswerValue},
		{"Deliberate", game.AnswerValue},
		{"Demon's Due", game.AnswerValue},
		{"Dina's Guidance", game.AnswerValue},
		{"Draconic Lore", game.AnswerValue},
		{"Dream Salvage", game.AnswerValue},
		{"Dream Twist", game.AnswerValue},
		{"Eladamri's Call", game.AnswerValue},
		{"Enhanced Awareness", game.AnswerValue},
		{"Faithless Salvaging", game.AnswerValue},
		{"Focus the Mind", game.AnswerValue},
		{"Forbidden Alchemy", game.AnswerValue},
		{"Heroes' Reunion", game.AnswerValue},
		{"Hieroglyphic Illumination", game.AnswerValue},
		{"Ignite the Beacon", game.AnswerValue},
		{"Inspiration", game.AnswerValue},
		{"Into the Story", game.AnswerValue},
		{"Jace's Ingenuity", game.AnswerValue},
		{"Long-Term Plans", game.AnswerValue},
		{"Loyal Tutor", game.AnswerValue},
		{"Meditation Puzzle", game.AnswerValue},
		{"Meeting of Minds", game.AnswerValue},
		{"Memory Deluge", game.AnswerValue},
		{"Mental Journey", game.AnswerValue},
		{"Mystical Teachings", game.AnswerValue},
		{"Natural Connection", game.AnswerValue},
		{"Nourish", game.AnswerValue},
		{"Oona's Grace", game.AnswerValue},
		{"Otherworldly Gaze", game.AnswerValue},
		{"Pop Quiz", game.AnswerValue},
		{"Pyretic Ritual", game.AnswerValue},
		{"Quick Study", game.AnswerValue},
		{"Rain of Revelation", game.AnswerValue},
		{"Rakshasa's Bargain", game.AnswerValue},
		{"Reach Through Mists", game.AnswerValue},
		{"Restore with Empathy", game.AnswerValue},
		{"Resupply", game.AnswerValue},
		{"Revitalize", game.AnswerValue},
		{"Reviving Dose", game.AnswerValue},
		{"Ritual of Rejuvenation", game.AnswerValue},
		{"Sarkhan's Triumph", game.AnswerValue},
		{"Shared Summons", game.AnswerValue},
		{"Soothing Balm", game.AnswerValue},
		{"Soul's Grace", game.AnswerValue},
		{"Stroke of Genius", game.AnswerValue},
		{"Sylvan Bounty", game.AnswerValue},
		{"Tax Draw", game.AnswerValue},
		{"Think Twice", game.AnswerValue},
		{"Thought Scour", game.AnswerValue},
		{"Trapmaker's Snare", game.AnswerValue},
		{"Unexpected Assistance", game.AnswerValue},
		{"Vampiric Tutor", game.AnswerValue},
		{"War Report", game.AnswerValue},
		{"Weather the Storm", game.AnswerValue},
		{"Weave Fate", game.AnswerValue},
		{"Whispers of the Muse", game.AnswerValue},
		{"Whitesun's Passage", game.AnswerValue},
		{"Wildwood Rebirth", game.AnswerValue},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
