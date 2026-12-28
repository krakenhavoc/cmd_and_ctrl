package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8820: the creature tokens a precon creature's death leaves are
// declared on its dies row, so the bot's kill and sweep prices
// (selfDiesTokens, sweepAftermath) take them off what the death gains.
// Ancient Stone Idol's 6/12 was undeclared, and the bot paid 11 life for a
// Toxic Deluge that turned it into a 6/12 trampler.
func TestPreconDeathTokensAreDeclared(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		want         game.Purpose
	}{
		{"Ancient Stone Idol", "5f981cca-5cd9-49e4-ab1a-bbbf6fc7e737", game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 6, CreatureTokenToughness: 12, CreatureTokenKeywords: "trample"}},
		{"Worldspine Wurm", "254f87cc-e0c2-484d-b5e8-1ea8c366990c", game.Purpose{Fires: game.FiresSelfDies, Tokens: 3, CreatureTokens: 3, CreatureTokenPower: 5, CreatureTokenToughness: 5, CreatureTokenKeywords: "trample"}},
		{"Hooded Hydra", "637ddd65-112d-40f7-9bab-a61724d9165c", game.Purpose{Fires: game.FiresSelfDies, TokensCounted: game.TokenCountSourcePlusOneCounters, CreatureTokenPower: 1, CreatureTokenToughness: 1}},
		{"Chasm Skulker", "69facbc7-3859-4716-b627-5199571fb3cf", game.Purpose{Fires: game.FiresSelfDies, TokensCounted: game.TokenCountSourcePlusOneCounters, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "islandwalk"}},
		{"Boss's Chauffeur", "5a6176cc-98bf-43ac-815a-1f19c4e9329c", game.Purpose{Fires: game.FiresSelfDies, TokensCounted: game.TokenCountSourcePlusOneCounters, CreatureTokenPower: 1, CreatureTokenToughness: 1}},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok || s.Name != c.name {
			t.Errorf("%s is not in the catalog under %s", c.name, c.oracle)
			continue
		}
		found := false
		for _, r := range s.Triggered {
			p := r.Purpose
			if r.Dies && p.Fires == c.want.Fires && p.Tokens == c.want.Tokens && p.CreatureTokens == c.want.CreatureTokens &&
				p.TokensCounted == c.want.TokensCounted && p.CreatureTokenPower == c.want.CreatureTokenPower &&
				p.CreatureTokenToughness == c.want.CreatureTokenToughness && p.CreatureTokenKeywords == c.want.CreatureTokenKeywords {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no dies row declares %+v", c.name, c.want)
		}
	}
}
