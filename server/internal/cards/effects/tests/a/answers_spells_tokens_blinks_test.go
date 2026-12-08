package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_tokens_blinks_test.go — ADR 0009's amendment of
// 2026-10-30 (#4734), slice 6's eleventh batch: token makers, blinks and
// the mixed instants whose clauses an earlier batch already reads. Each
// declares the union of what its clauses give (sweep ruling 4).
// Creature tokens that enter untapped are makes_blocker (sweep ruling
// 7; Empty the Pits' tokens enter tapped, so it is value), amass is
// pump and makes_blocker (sweep ruling 15), and populate is
// makes_blocker. Exiling your own creature and returning it is survive,
// and a blink that can also hit an opponent's permanent adds remove.
// Proliferate can raise power and toughness, so it is pump. Counters,
// removal, shrinks and damage are remove, a tap is restrict, an untap is
// combat_grant, and graveyard exile is graveyard.

// TestTokenBlinkAndMixedInstantsDeclare pins every card of the batch.
func TestTokenBlinkAndMixedInstantsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Acrobatic Maneuver", game.AnswerSurvive},
		{"Advent of the Wurm", game.AnswerMakesBlocker},
		{"Atomize", game.AnswerPump | game.AnswerRemove},
		{"Backlash", game.AnswerRemove | game.AnswerRestrict},
		{"Beast Attack", game.AnswerMakesBlocker},
		{"Beckon Apparition", game.AnswerGraveyard | game.AnswerMakesBlocker},
		{"Blur", game.AnswerSurvive},
		{"Crush Dissent", game.AnswerPump | game.AnswerRemove | game.AnswerMakesBlocker},
		{"Deceive the Messenger", game.AnswerPump | game.AnswerRemove | game.AnswerMakesBlocker},
		{"Deliver from Chaos", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Elephant Ambush", game.AnswerMakesBlocker},
		{"Elven Ambush", game.AnswerMakesBlocker},
		{"Empty the Pits", game.AnswerValue},
		{"Errand of Duty", game.AnswerMakesBlocker},
		{"Eyes in the Skies", game.AnswerMakesBlocker},
		{"Fire Nation Attacks", game.AnswerMakesBlocker},
		{"First Stage of Magic Design", game.AnswerPump | game.AnswerRemove},
		{"Flicker of Fate", game.AnswerSurvive | game.AnswerRemove},
		{"Flip the Switch", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Flurry of Wings", game.AnswerMakesBlocker},
		{"Fractal Anomaly", game.AnswerMakesBlocker},
		{"Fungal Infection", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Germinate Recruits", game.AnswerMakesBlocker},
		{"Glimmerburst", game.AnswerMakesBlocker},
		{"Goblin Wizardry", game.AnswerMakesBlocker},
		{"Hire a Crew", game.AnswerPump | game.AnswerMakesBlocker},
		{"Justiciar's Portal", game.AnswerSurvive | game.AnswerCombatGrant},
		{"Luxurious Libation", game.AnswerPump | game.AnswerMakesBlocker},
		{"March of the Multitudes", game.AnswerMakesBlocker},
		{"Momentary Blink", game.AnswerSurvive},
		{"Muse's Encouragement", game.AnswerMakesBlocker},
		{"Mystic Genesis", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Personify", game.AnswerSurvive | game.AnswerMakesBlocker},
		{"Recruit the Worthy", game.AnswerMakesBlocker},
		{"Rise of the Dread Marn", game.AnswerMakesBlocker},
		{"Saruman's Trickery", game.AnswerPump | game.AnswerRemove | game.AnswerMakesBlocker},
		{"Slip On the Ring", game.AnswerSurvive},
		{"Spaceshift", game.AnswerSurvive | game.AnswerRemove},
		{"Spoils of Blood", game.AnswerMakesBlocker},
		{"Sprout", game.AnswerMakesBlocker},
		{"Sprout Swarm", game.AnswerMakesBlocker},
		{"Startle", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Take Up Arms", game.AnswerMakesBlocker},
		{"Thoughtweft Gambit", game.AnswerRestrict | game.AnswerCombatGrant},
		{"Turn to Mist", game.AnswerSurvive | game.AnswerRemove},
		{"Vile Rebirth", game.AnswerGraveyard | game.AnswerMakesBlocker},
		{"Whisper of the Dross", game.AnswerPump | game.AnswerRemove},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
