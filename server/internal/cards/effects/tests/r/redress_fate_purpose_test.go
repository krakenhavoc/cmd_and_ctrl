package testsr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7709: Redress Fate declares what it returns, every artifact and
// enchantment card from its controller's graveyard, so a policy can see
// that an empty graveyard makes the spell do nothing.
func TestRedressFateDeclaresItsGraveyardReturn(t *testing.T) {
	p := game.CardPurposeOf(game.Card{OracleID: "e8ff6780-5f22-42fa-a7c1-7406e8203063"})
	if p.ReturnsOwnGraveyard != game.SweepArtifactsAndEnchantments {
		t.Errorf("Redress Fate's ReturnsOwnGraveyard is %q, want %q", p.ReturnsOwnGraveyard, game.SweepArtifactsAndEnchantments)
	}
}
