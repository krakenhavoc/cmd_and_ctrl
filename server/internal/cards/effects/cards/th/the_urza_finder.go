package cardsth

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Urza Finder — {2}{W}{U} Legendary Creature — Human Scotsman Artificer
// 0/0 (Unknown Event, GAP8 batch g012, #6479):
//
//	"Whenever The Urza Finder enters or attacks, choose a random
//	 Eternal-legal nonland card with the word "Urza" in its name. You may
//	 cast a copy of it without paying its mana cost.
//	 The Urza Finder gets +1/+1 for each different card name with "Urza" in
//	 it from among permanents you control. ("Urza's" counts.)"
//
// One trigger with two conditions. It draws one catalog nonland card whose
// name contains "Urza" (case-insensitive, so "Urza's" counts) and that is
// legal in Legacy or Vintage (effects.EternalLegal) on the keyed pick stream
// (seam S8-03; the owner's Q2 a makes the C2 catalog the pool), creates a
// copy of it outside the game and offers its cast without paying its mana
// cost while the trigger resolves (CR 707.12, 608.2g); a copy not cast
// ceases to exist (CR 707.10a).
//
// The pump is a layer 7c modification of the Finder alone, counting the
// distinct names containing "Urza" among the permanents its controller
// controls, itself included (its own name has "Urza" in it, so it is at
// least 1/1). A face-down permanent has no name (CR 708.2) and does not
// count. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d66ccf1d-6442-465d-82e7-cc4890cc79d6",
		Name:         "The Urza Finder",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     `The Urza Finder gets +1/+1 for each different card name with "Urza" in it from among permanents you control.`,
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfCreature,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := theUrzaFinderNames(g, source)
				c.Power += n
				c.Toughness += n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks(`The Urza Finder — choose a random Eternal-legal nonland card with "Urza" in its name; you may cast a copy of it without paying its mana cost`,
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.RandomCatalogTemplate(ctx, game.CatalogCardFilter{NonLand: true, NameContains: "Urza", LegalIn: effects.EternalLegal})
					if !ok {
						return nil
					}
					effects.CopyCatalogCardsAndOfferCast(ctx, []game.Card{t}, true, 0)
					return nil
				}),
		},
	})
}

// theUrzaFinderNames counts the different names with "Urza" in them among
// the permanents the source's controller controls.
func theUrzaFinderNames(g *game.Game, source *game.Card) int {
	if g == nil || source == nil {
		return 0
	}
	seen := map[string]bool{}
	for _, c := range g.Battlefield.Cards {
		if c.Controller != source.Controller || c.FaceDown {
			continue
		}
		// S11-14: a permanent with all card names has every card name
		// with "Urza" in it (CR 201.2a), read from the card database.
		if game.HasAllCardNames(c) {
			for _, n := range game.CatalogCardNamesForEffect(game.CatalogCardFilter{NameContains: "Urza"}) {
				seen[strings.ToLower(n)] = true
			}
		}
		for _, n := range game.ObjectNames(c) {
			if strings.Contains(strings.ToLower(n), "urza") {
				seen[strings.ToLower(n)] = true
			}
		}
	}
	return len(seen)
}
