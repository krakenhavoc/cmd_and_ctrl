package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_pumps_more_test.go — ADR 0009's amendment of 2026-10-30
// (#4734), slice 6's twelfth batch: the pump and untap instants the
// second batch (answers_spells_pumps_test.go) left out because their
// size is counted (+X/+X where X is devotion, lands, Elves or life
// gained), they pump only attackers or only blockers, or they untap.
// +N/+N, +X/+X and proliferate are pump, and an untap or a combat
// keyword is combat_grant (sweep ruling 14). Riders that answer nothing
// (draw, learn, life) add nothing.

// TestCountedPumpAndUntapInstantsDeclare pins every card of the batch.
func TestCountedPumpAndUntapInstantsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Accelerated Mutation", game.AnswerPump},
		{"Aliban's Tower", game.AnswerPump},
		{"Army of Allah", game.AnswerPump},
		{"Aspect of Hydra", game.AnswerPump},
		{"Auron's Inspiration", game.AnswerPump},
		{"Boon of Boseiju", game.AnswerPump | game.AnswerCombatGrant},
		{"Captain's Defense", game.AnswerPump},
		{"Claws Out", game.AnswerPump},
		{"Enthusiastic Study", game.AnswerPump | game.AnswerCombatGrant},
		{"Fortifying Draught", game.AnswerPump},
		{"Gallantry", game.AnswerPump},
		{"Gerrard's Command", game.AnswerPump | game.AnswerCombatGrant},
		{"Gleam of Resistance", game.AnswerPump | game.AnswerCombatGrant},
		{"Grow Extra Arms", game.AnswerPump},
		{"Inner Calm, Outer Strength", game.AnswerPump},
		{"Inspirit", game.AnswerPump | game.AnswerCombatGrant},
		{"Morale", game.AnswerPump},
		{"Muscle Burst", game.AnswerPump},
		{"Ornamental Courage", game.AnswerPump | game.AnswerCombatGrant},
		{"Piety", game.AnswerPump},
		{"Pursue Glory", game.AnswerPump},
		{"Radstorm", game.AnswerPump},
		{"Rally to Battle", game.AnswerPump | game.AnswerCombatGrant},
		{"Rallying Roar", game.AnswerPump | game.AnswerCombatGrant},
		{"Red Alert!", game.AnswerPump},
		{"Refocus", game.AnswerCombatGrant},
		{"Righteousness", game.AnswerPump},
		{"Steady Progress", game.AnswerPump},
		{"Strength of Cedars", game.AnswerPump},
		{"To Arms!", game.AnswerCombatGrant},
		{"Trumpet Blast", game.AnswerPump},
		{"Vitalize", game.AnswerCombatGrant},
		{"Volcanic Rush", game.AnswerPump | game.AnswerCombatGrant},
		{"Wirewood Pride", game.AnswerPump},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
