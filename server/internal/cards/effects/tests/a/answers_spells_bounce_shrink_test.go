package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_bounce_shrink_test.go — ADR 0009's amendment of
// 2026-10-30 (#4734), slice 6's sixth batch: the catalog's plain bounce,
// tuck, shrink, edict and sweep instants. Each declares remove: bounce
// and a counterspell-like "return target spell" are removal on the
// curated decks' precedent, -N/-N and -N/-0 are shrinks (sweep ruling
// 1), and an edict or a "destroy all" sweep removes with no target.
// remove keeps today's windows, so no stop is lost. Riders that answer
// nothing (draw, scry, surveil, learn, life, a Treasure or Food token)
// add nothing. Two cards declare otherwise: Dramatic Rescue is printed
// to save your own creature, so it adds survive, and Noxious Revival
// puts a card from a graveyard on top of its library, which answers a
// reanimation target (graveyard).

// TestBounceShrinkAndEdictInstantsDeclare pins every card of the batch.
func TestBounceShrinkAndEdictInstantsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Agony Warp", game.AnswerRemove},
		{"Arcane Subtraction", game.AnswerRemove},
		{"Aura Extraction", game.AnswerRemove},
		{"Back to Nature", game.AnswerRemove},
		{"Banishing Betrayal", game.AnswerRemove},
		{"Befuddle", game.AnswerRemove},
		{"Bewilder", game.AnswerRemove},
		{"Bewildering Blizzard", game.AnswerRemove},
		{"Blinding Spray", game.AnswerRemove},
		{"Boil", game.AnswerRemove},
		{"Bounce Off", game.AnswerRemove},
		{"Break Under Pressure", game.AnswerRemove},
		{"Call to Heel", game.AnswerRemove},
		{"Capsize", game.AnswerRemove},
		{"Clip Wings", game.AnswerRemove},
		{"Collective Nightmare", game.AnswerRemove},
		{"Constricting Tendrils", game.AnswerRemove},
		{"Consume the Meek", game.AnswerRemove},
		{"Cower in Fear", game.AnswerRemove},
		{"Cruel Finality", game.AnswerRemove},
		{"Cut the Earthly Bond", game.AnswerRemove},
		{"Dark Deed", game.AnswerRemove},
		{"Dazzling Lights", game.AnswerRemove},
		{"Deal Gone Bad", game.AnswerRemove},
		{"Death Wind", game.AnswerRemove},
		{"Depower", game.AnswerRemove},
		{"Depths of Desire", game.AnswerRemove},
		{"Disfigure", game.AnswerRemove},
		{"Dismember", game.AnswerRemove},
		{"Disorient", game.AnswerRemove},
		{"Disperse", game.AnswerRemove},
		{"Divide by Zero", game.AnswerRemove},
		{"Dramatic Rescue", game.AnswerSurvive | game.AnswerRemove},
		{"Ephara's Dispersal", game.AnswerRemove},
		{"Eyes of the Beholder", game.AnswerRemove},
		{"Fatal Fumes", game.AnswerRemove},
		{"Feeding Frenzy", game.AnswerRemove},
		{"Festive Funeral", game.AnswerRemove},
		{"Fight to the Death", game.AnswerRemove},
		{"Flatten", game.AnswerRemove},
		{"Fleeting Distraction", game.AnswerRemove},
		{"Flunk", game.AnswerRemove},
		{"Foul Renewal", game.AnswerRemove},
		{"Galestrike", game.AnswerRemove},
		{"Grasp of Darkness", game.AnswerRemove},
		{"Griptide", game.AnswerRemove},
		{"Hampering Snare", game.AnswerRemove},
		{"Hydrosurge", game.AnswerRemove},
		{"Hysterical Blindness", game.AnswerRemove},
		{"Jace's Scrutiny", game.AnswerRemove},
		{"Lash of the Whip", game.AnswerRemove},
		{"Last Gasp", game.AnswerRemove},
		{"Leave in the Dust", game.AnswerRemove},
		{"Locust Spray", game.AnswerRemove},
		{"Lose Hope", game.AnswerRemove},
		{"Lost in a Labyrinth", game.AnswerRemove},
		{"Make Obsolete", game.AnswerRemove},
		{"Marsh Gas", game.AnswerRemove},
		{"Moment of Craving", game.AnswerRemove},
		{"Natural Obsolescence", game.AnswerRemove},
		{"Nightmare's Thirst", game.AnswerRemove},
		{"Nightmarish End", game.AnswerRemove},
		{"Noxious Revival", game.AnswerGraveyard},
		{"Out of the Way", game.AnswerRemove},
		{"Overkill", game.AnswerRemove},
		{"Pull Under", game.AnswerRemove},
		{"Repeal", game.AnswerRemove},
		{"Reprieve", game.AnswerRemove},
		{"Repulse", game.AnswerRemove},
		{"Run Afoul", game.AnswerRemove},
		{"Run Aground", game.AnswerRemove},
		{"Savor", game.AnswerRemove},
		{"Scorpion's Sting", game.AnswerRemove},
		{"Serene Heart", game.AnswerRemove},
		{"Settle the Wreckage", game.AnswerRemove},
		{"Shocking Grasp", game.AnswerRemove},
		{"Shrink", game.AnswerRemove},
		{"Sink into Stupor", game.AnswerRemove},
		{"Slice from the Shadows", game.AnswerRemove},
		{"Snap", game.AnswerRemove},
		{"Soothing of Sméagol", game.AnswerRemove},
		{"Soul Shatter", game.AnswerRemove},
		{"Stab", game.AnswerRemove},
		{"Strangling Spores", game.AnswerRemove},
		{"Strip Bare", game.AnswerRemove},
		{"Sudden Death", game.AnswerRemove},
		{"Sudden Edict", game.AnswerRemove},
		{"Suffocating Fumes", game.AnswerRemove},
		{"Syphon Fuel", game.AnswerRemove},
		{"Tar Snare", game.AnswerRemove},
		{"Tempest of Light", game.AnswerRemove},
		{"Throttle", game.AnswerRemove},
		{"Tranquil Domain", game.AnswerRemove},
		{"Turn the Tide", game.AnswerRemove},
		{"Ulcerate", game.AnswerRemove},
		{"Uncomfortable Chill", game.AnswerRemove},
		{"Unexplained Disappearance", game.AnswerRemove},
		{"Unsubstantiate", game.AnswerRemove},
		{"When Fluffy Bunnies Attack", game.AnswerRemove},
		{"Whisk Away", game.AnswerRemove},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
