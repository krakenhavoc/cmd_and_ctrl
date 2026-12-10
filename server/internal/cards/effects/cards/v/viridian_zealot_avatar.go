package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Viridian Zealot Avatar — Vanguard (MTGO Vanguard, hand +0, life +2):
//
//	"{2}, Sacrifice a creature: Destroy target artifact or enchantment. Search
//	 your library for a card with the same name as the sacrificed creature,
//	 reveal that card, put it into your hand, then shuffle."
//
// An activated ability of a vanguard, activated from its owner's command zone
// (CR 902.7, ADR 0232). The target is chosen before the creature is
// sacrificed (CR 602.2b); the destruction and then the search are one
// resolution. The name is the sacrificed creature's as it last existed on the
// battlefield (CR 608.2h), a card with that name is a stated quality so the
// search may come up empty (CR 701.23b), and the library is shuffled whether or
// not a card was found. A target gone by resolution fizzles the whole ability
// (CR 608.2b). The row declares itself a sacrifice outlet. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "37cfa6a7-a695-42d0-b2b0-27c6d6790460",
		Name:         "Viridian Zealot Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Sacrifice a creature: Destroy target artifact or enchantment. Search your library for a card with the same name as the sacrificed creature, reveal that card, put it into your hand, then shuffle.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.SacrificeACreature()),
			Targets: effects.TargetPermanent("target artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind == game.TargetCard {
						if err := (effects.DestroyTarget{Target: t.ID}).Apply(ctx); err != nil {
							return err
						}
						break
					}
				}
				info, ok := ctx.SacrificedPermanent()
				if !ok {
					return nil
				}
				name := info.Characteristic.Name
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: func(c game.Card) bool { return game.CharacteristicSharesName(info.Characteristic, c) },
					Dest:      game.ZoneHand,
					Limit:     1,
					Reveal:    true,
					Shuffle:   true,
					Reason:    "Viridian Zealot Avatar — a card named " + name,
				}.Apply(ctx)
			},
		}},
	})
}
