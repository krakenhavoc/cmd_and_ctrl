package testsms

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6610: Mystic Confluence's bounce mode declares that it answers a
// creature, so the bot prices a pick of its own creature as the loss it
// is. Undeclared, returning its own Sun Titan three times was the mode
// proxy, 3.00, above drawing three cards.
func TestMysticConfluenceBounceAnswersACreature(t *testing.T) {
	spec, ok := effects.Lookup("cd11c27b-9368-4622-bc5a-2e0b993cc42b")
	if !ok || spec.Modes == nil || len(spec.Modes.Options) != 3 {
		t.Fatal("Mystic Confluence is not registered with three modes")
	}
	if !spec.Modes.Options[1].Purpose.Answers.Has(game.AnswerRemove) {
		t.Errorf("the bounce mode declares %+v, want it to answer remove", spec.Modes.Options[1].Purpose)
	}
}
