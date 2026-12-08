package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP10 seam S10-01 (#6479): Valko Indorian, Researcher's Rulebreaker
// lifts the colour identity of artifact and enchantment cards only. Basic
// lands of another colour are not named, so they stay refused.
func TestRulebreakerValkoResearcherLiftsIdentityForArtifactsAndEnchantments(t *testing.T) {
	cmd := basicLegal("Valko Indorian, Researcher", "Legendary Creature — Human Wizard", "W", "U")
	cmd.OracleText = "Rulebreaker — If Valko Indorian, Researcher is your Commander, you may include all artifacts and enchantments in your deck regardless of color identity.\nArtifacts and enchantments you own everywhere become both types. (This applies to your library, hand, battlefield, and so on.)\nWhenever you cast an artifact or enchantment spell, put a +1/+1 counter on Valko Indorian."
	list := rulebreakerSwampDeck(cmd,
		basicLegal("Red Relic", "Artifact", "R"),
		basicLegal("Green Aura", "Enchantment — Aura", "G"),
		basicLegal("Black Bear", "Creature — Bear", "B"),
		basicLegal("Mountain", "Basic Land — Mountain", "R"),
	)
	err := Validate(list, game.FormatCommander)
	for _, ok := range []string{"Red Relic", "Green Aura"} {
		if hasColorIdentityViolation(err, ok) {
			t.Errorf("%s was refused: %v", ok, err)
		}
	}
	for _, bad := range []string{"Black Bear", "Mountain"} {
		if !hasColorIdentityViolation(err, bad) {
			t.Errorf("%s was allowed: %v", bad, err)
		}
	}
}
