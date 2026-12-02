package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// OldF042EldraziSliverToken is Slivdrazi Monstrosity's 1/1 colorless Eldrazi Sliver creature token
// with "Sacrifice this creature: Add {C}." (the Eldrazi Spawn's mana ability, which needs no tap).
func OldF042EldraziSliverToken() game.Card { return TokenFromCatalog(printedOldF042EldraziSliverToken) }

// printedOldF042EldraziSliverToken is the token as PRINTED — the ability included, registered in
// TokenTemplates. No printed token card is in the dump; the key is the slug.
func printedOldF042EldraziSliverToken() TokenTemplate {
	return TokenTemplate{
		Slug: "eldrazi-sliver",
		Card: game.Card{
			Name:      "Eldrazi Sliver",
			TypeLine:  "Token Creature — Eldrazi Sliver",
			Power:     1,
			Toughness: 1,
		},
		Mana: []game.ManaAbilityShape{{
			SacrificeCost: true,
			Produced:      "{C}",
			Label:         "Sacrifice this creature: Add {C}",
		}},
		Text: "Sacrifice this creature: Add {C}.",
	}
}
