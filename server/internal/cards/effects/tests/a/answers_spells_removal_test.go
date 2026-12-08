package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_removal_test.go — ADR 0009's amendment of 2026-10-30
// (#4734), slice 6's fourth batch: the catalog's plain destroy and exile
// instants. Each declares remove, as Murder does: remove keeps today's
// windows, so no stop is lost. The batch takes cards whose printed text
// is "Destroy target …" or "Exile target …" aimed at something that is
// not yours, with riders that answer nothing (draw, surveil, life, a
// basic land or a Clue, Map or creature token for the removed
// permanent's controller). A removal spell that then populates
// (Sundering Growth, Trostani's Judgment) adds makes_blocker (sweep
// ruling 15). Graveyard exile (graveyard), a blink (survive) and
// proliferate (pump) are left for a later batch.

// TestRemovalInstantsDeclare pins every card of the batch.
func TestRemovalInstantsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Abrupt Decay", game.AnswerRemove},
		{"Airship Crash", game.AnswerRemove},
		{"Assassin's Trophy", game.AnswerRemove},
		{"Bedevil", game.AnswerRemove},
		{"Bilbo's Deadly Slice", game.AnswerRemove},
		{"Bovine Intervention", game.AnswerRemove},
		{"Broken Wings", game.AnswerRemove},
		{"Chill to the Bone", game.AnswerRemove},
		{"Crib Swap", game.AnswerRemove},
		{"Death Rattle", game.AnswerRemove},
		{"Death in the Family", game.AnswerRemove},
		{"Deathsprout", game.AnswerRemove},
		{"Disenchant", game.AnswerRemove},
		{"Divine Verdict", game.AnswerRemove},
		{"Eaten by Spiders", game.AnswerRemove},
		{"Erode", game.AnswerRemove},
		{"Excise", game.AnswerRemove},
		{"Excise the Imperfect", game.AnswerRemove},
		{"Fell the Profane", game.AnswerRemove},
		{"Final Death", game.AnswerRemove},
		{"Flesh to Dust", game.AnswerRemove},
		{"Fracture", game.AnswerRemove},
		{"Gallant Strike", game.AnswerRemove},
		{"Get Lost", game.AnswerRemove},
		{"Grip of Desolation", game.AnswerRemove},
		{"Harsh Annotation", game.AnswerRemove},
		{"He's Dead, Jim", game.AnswerRemove},
		{"Hideous End", game.AnswerRemove},
		{"Hour of Defeat", game.AnswerRemove},
		{"Killing Glare", game.AnswerRemove},
		{"Make Your Move", game.AnswerRemove},
		{"Mortality Spear", game.AnswerRemove},
		{"Murderous Cut", game.AnswerRemove},
		{"Nature's Claim", game.AnswerRemove},
		{"Not on My Watch", game.AnswerRemove},
		{"Noxious Grasp", game.AnswerRemove},
		{"Pile On", game.AnswerRemove},
		{"Plummet", game.AnswerRemove},
		{"Price of Fame", game.AnswerRemove},
		{"Protective Response", game.AnswerRemove},
		{"Putrefy", game.AnswerRemove},
		{"Quiet Purity", game.AnswerRemove},
		{"Radiant Purge", game.AnswerRemove},
		{"Radiant's Judgment", game.AnswerRemove},
		{"Reaver Ambush", game.AnswerRemove},
		{"Relic Crush", game.AnswerRemove},
		{"Rend Flesh", game.AnswerRemove},
		{"Rend Spirit", game.AnswerRemove},
		{"Repel Calamity", game.AnswerRemove},
		{"Resculpt", game.AnswerRemove},
		{"Return to the Earth", game.AnswerRemove},
		{"Shoot the Sheriff", game.AnswerRemove},
		{"Skycrash", game.AnswerRemove},
		{"Spin Out", game.AnswerRemove},
		{"Stand Up for Yourself", game.AnswerRemove},
		{"Sudden Strike", game.AnswerRemove},
		{"Sundering Growth", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Surge of Righteousness", game.AnswerRemove},
		{"Swat", game.AnswerRemove},
		{"Terminal Criticism", game.AnswerRemove},
		{"Terminate", game.AnswerRemove},
		{"Trostani's Judgment", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Unified Strike", game.AnswerRemove},
		{"Unmake", game.AnswerRemove},
		{"Volcanic Upheaval", game.AnswerRemove},
		{"Wander Off", game.AnswerRemove},
		{"Your Fate Ends Here", game.AnswerRemove},
		{"Zuko's Exile", game.AnswerRemove},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
