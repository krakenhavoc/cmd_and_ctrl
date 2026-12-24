package testsi

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7823: a multikicker's payoff per kick is declared with KickedEach, and
// only there; a kicked graveyard return is one creature card per kick.
func TestKickedEachGuard(t *testing.T) {
	multikicker := []game.AdditionalCost{effects.Multikicker("{G}", 20)}
	kicker := []game.AdditionalCost{{Key: game.KickerKey, Optional: true, ManaCost: "{1}"}}
	wolf := &game.Purpose{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2}
	ok := []effects.Spec{
		{Name: "Wolves", OptionalCosts: multikicker, Purpose: game.Purpose{KickedEach: true, Kicked: wolf}},
		{Name: "Returns", OptionalCosts: multikicker, Purpose: game.Purpose{KickedEach: true, Kicked: &game.Purpose{
			GraveyardReturn: &game.GraveyardReturn{Kind: game.ReturnsCreature, Cards: 1}}}},
	}
	for _, spec := range ok {
		if msg := effectstest.Refusal(func() { effects.CheckConditionalPurposes(spec) }); msg != "" {
			t.Errorf("%s refused: %s", spec.Name, msg)
		}
	}
	for _, c := range []struct {
		name string
		spec effects.Spec
		want string
	}{
		{"each on a kicker", effects.Spec{Name: "X", OptionalCosts: kicker, Purpose: game.Purpose{KickedEach: true, Kicked: wolf}}, "KickedEach"},
		{"each with no kicked", effects.Spec{Name: "X", OptionalCosts: multikicker, Purpose: game.Purpose{KickedEach: true}}, "KickedEach"},
		{"multikicker without each", effects.Spec{Name: "X", OptionalCosts: multikicker, Purpose: game.Purpose{Kicked: wolf}}, "not exactly one kicker"},
		{"return to hand", effects.Spec{Name: "X", OptionalCosts: multikicker, Purpose: game.Purpose{KickedEach: true, Kicked: &game.Purpose{
			GraveyardReturn: &game.GraveyardReturn{Kind: game.ReturnsCreature, Cards: 1, ToHand: true}}}}, "kicked GraveyardReturn"},
	} {
		if msg := effectstest.Refusal(func() { effects.CheckConditionalPurposes(c.spec) }); !strings.Contains(msg, c.want) {
			t.Errorf("%s: got %q, want a refusal naming %q", c.name, msg, c.want)
		}
	}
}
