package testss82v

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// search_cast_purpose_test.go is #6696's registration guards:
// SearchesLibrary belongs to the card, and a you_cast row names a kind of
// spell the engine knows.
func TestSearchAndCastPurposeGuards(t *testing.T) {
	for _, tc := range []struct {
		name string
		slot effects.PurposeSlot
		p    game.Purpose
		want string // "" registers
	}{
		{"a spell that searches", effects.PurposeOnCard, game.Purpose{Tutors: 1, SearchesLibrary: true}, ""},
		{"a row that searches", effects.PurposeOnActivated, game.Purpose{Tutors: 1, SearchesLibrary: true}, "SearchesLibrary off the card"},
		{"an artifact cast", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsArtifact, Draws: 1}, ""},
		{"a historic cast", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsHistoric, Draws: 1}, ""},
		{"a colorless creature cast that manifests", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsColorlessCreature, Manifests: 1}, ""},
		{"a manifest without a frequency", effects.PurposeOnTriggered, game.Purpose{Manifests: 1}, "Manifests without Fires"},
		{"a negative manifest", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouCast, Manifests: -1}, "negative amount"},
		{"a face-down 2/2 from the hand (#7916)", effects.PurposeOnActivated, game.Purpose{FaceDown: 1, FaceDownFromHand: true}, ""},
		{"a hand manifest with no count", effects.PurposeOnActivated, game.Purpose{FaceDownFromHand: true}, "FaceDownFromHand"},
		{"a negative face-down 2/2", effects.PurposeOnCard, game.Purpose{FaceDown: -1}, "FaceDown below zero"},
		{"a face-down 2/2 for each cast", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouCast, FaceDown: 1}, "FaceDown on a you_cast row"},
		{"an unknown kind", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresYouCast, CastSpells: "goblin", Draws: 1}, "CastSpells"},
		{"a kind on another frequency", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentSearch, CastSpells: game.CastSpellsArtifact, Draws: 1}, "CastSpells"},
		{"an opponent's search", effects.PurposeOnTriggered, game.Purpose{Fires: game.FiresOpponentSearch, LifeGain: 1, Draws: 1}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := effectstest.Refusal(func() { effects.CheckPurpose("Test Card", "test", tc.slot, tc.p) })
			if (tc.want == "") != (got == "") || !strings.Contains(got, tc.want) {
				t.Errorf("CheckPurpose said %q, want %q", got, tc.want)
			}
		})
	}
}
