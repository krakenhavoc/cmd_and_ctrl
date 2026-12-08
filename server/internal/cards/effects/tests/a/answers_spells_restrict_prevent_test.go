package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_restrict_prevent_test.go — ADR 0009's amendment of
// 2026-10-30 (#4734), slice 6's tenth batch: tappers, fogs and graveyard
// hate. Tapping a creature, artifact or land, keeping it tapped, a stun
// counter, "can't block" and "can't cast" declare restrict (sweep
// ruling 14). "Prevent all combat damage" declares prevent.
// Exiling cards from a graveyard declares graveyard (ADR 0142's
// amendment of 2026-10-31). Riders that answer nothing (draw, scry,
// investigate, learn, life, mill) add nothing. Fog itself stays
// undeclared, as the undeclared cast internal/legal's tests pin.

// TestTapperFogAndGraveyardInstantsDeclare pins every card of the batch.
func TestTapperFogAndGraveyardInstantsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Angelsong", game.AnswerPrevent},
		{"Chill of the Grave", game.AnswerRestrict},
		{"Coffin Purge", game.AnswerGraveyard},
		{"Cremate", game.AnswerGraveyard},
		{"Crippling Chill", game.AnswerRestrict},
		{"Cryogenic Stasis", game.AnswerRestrict},
		{"Deluge", game.AnswerRestrict},
		{"Djeru's Renunciation", game.AnswerRestrict},
		{"Downpour", game.AnswerRestrict},
		{"Early Frost", game.AnswerRestrict},
		{"Enervate", game.AnswerRestrict},
		{"Expose Evil", game.AnswerRestrict},
		{"Fade from Memory", game.AnswerGraveyard},
		{"Feeling of Dread", game.AnswerRestrict},
		{"Glacial Grasp", game.AnswerRestrict},
		{"Haze of Pollen", game.AnswerPrevent},
		{"Hithlain Knots", game.AnswerRestrict},
		{"Lull", game.AnswerPrevent},
		{"Mana Short", game.AnswerRestrict},
		{"Metal Fatigue", game.AnswerRestrict},
		{"Mind Games", game.AnswerRestrict},
		{"Moment's Peace", game.AnswerPrevent},
		{"Ojutai's Breath", game.AnswerRestrict},
		{"Out Cold", game.AnswerRestrict},
		{"Pause for Reflection", game.AnswerPrevent},
		{"Plunge into Winter", game.AnswerRestrict},
		{"Pressure Point", game.AnswerRestrict},
		{"Purify the Grave", game.AnswerGraveyard},
		{"Rapid Decay", game.AnswerGraveyard},
		{"Repel the Darkness", game.AnswerRestrict},
		{"Riptide", game.AnswerRestrict},
		{"Root Snare", game.AnswerPrevent},
		{"Scarab Feast", game.AnswerGraveyard},
		{"Shadowfeed", game.AnswerGraveyard},
		{"Silence", game.AnswerRestrict},
		{"Study Break", game.AnswerRestrict},
		{"Stun", game.AnswerRestrict},
		{"Take into Custody", game.AnswerRestrict},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
