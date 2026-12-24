package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vigorous Farming — Enchantment {2}{G} (Alchemy: Bloomburrow, S82 GAP8 g006,
// #6479):
//
//	"Lands you control enter the battlefield untapped.
//	 At the beginning of your end step, the topmost land card in your library
//	 perpetually gains 'Whenever this land is tapped for mana, add an
//	 additional {G}.'"
//
// The gained ability is a triggered mana ability (CR 605.1b) in a bundle this
// card registers (ADR 0093, AbilityGrant.ManaTriggers, S8-02), granted
// perpetually (S7-04): it works once the land is on the battlefield, read off
// its composite key. The topmost land card is the one nearest the top as the
// trigger resolves; a library with no land card changes nothing.
//
// No simplification.
func init() {
	const key = "vigorous-farming/additional-green"
	effects.Register(effects.Spec{
		OracleID:     "4c3ff272-5b0b-40dc-a585-9d52598c1e1b",
		Name:         "Vigorous Farming",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{UntapsTappedEntries: game.TappedEntriesLands},
		Replacements: []game.ReplacementEffect{effects.B16LandsYouControlEnterUntapped()},
		Grants: []effects.AbilityGrant{{
			Key: key,
			ManaTriggers: []game.ManaTrigger{{
				Label: "Vigorous Farming's gift — add an additional {G}",
				AppliesTo: func(prod game.ManaProduced, source *game.Card, _ *game.Game) bool {
					return prod.SourceID() == source.InstanceID
				},
				Produced: effects.AddsFixedMana("{G}"),
			}},
			Text: "Whenever this land is tapped for mana, add an additional {G}.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Vigorous Farming — the topmost land card in your library perpetually gains \"Whenever this land is tapped for mana, add an additional {G}.\"",
				func(g *game.Game, item *game.StackItem) error {
					p := g.PlayerByIDForEffect(item.Controller)
					if p == nil || p.Library == nil {
						return nil
					}
					for i := len(p.Library.Cards) - 1; i >= 0; i-- {
						if p.Library.Cards[i].IsLand() {
							return effects.PerpetuallyModifyCard(effects.NewContext(g, item), p.Library.Cards[i].InstanceID, game.GrantAbilitiesMod(key))
						}
					}
					return nil
				}),
		},
	})
}
