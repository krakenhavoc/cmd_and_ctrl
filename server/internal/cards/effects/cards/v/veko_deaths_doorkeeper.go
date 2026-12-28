package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Veko, Death's Doorkeeper — Legendary Creature — Spirit Cleric {W}{B}, 1/3
// (Alchemy: Murders at Karlov Manor, S82 GAP8 g007, #6479):
//
//	"Extort
//	 {T}, Sacrifice a non-Spirit creature: Return target creature card from
//	 your graveyard to your hand. It perpetually becomes a Spirit, has base
//	 power and toughness 1/1, and gains 'You may pay {W/B} rather than pay
//	 this spell's mana cost.' Activate only as a sorcery."
//
// "Becomes a Spirit" replaces its creature types (S7-04's set-creature-types
// kind). The gained alternative cost is a bundle this card registers (ADR
// 0093), granted perpetually: the card's own offer wherever it is cast from
// (S8-02, game/perpetual_self_costs.go). The changes are made only to a card
// that reached its owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b3e1f70a-b760-4b26-8f49-5777008a8e12",
		Name:         "Veko, Death's Doorkeeper",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Extort("Veko, Death's Doorkeeper")},
		Grants: []effects.AbilityGrant{{
			Key:                  vekoHybridCost,
			SelfAlternativeCosts: []game.GrantedAlternativeCost{effects.Gap8PayRatherThan("perpetual-veko-hybrid", "{W/B}")},
			Text:                 "You may pay {W/B} rather than pay this spell's mana cost.",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:        "{T}, Sacrifice a non-Spirit creature: Return target creature card from your graveyard to your hand. It perpetually becomes a Spirit, has base power and toughness 1/1, and gains \"You may pay {W/B} rather than pay this spell's mana cost.\" Activate only as a sorcery.",
			Cost:         effects.Plus(effects.TapCost(), effects.SacrificeN(1, "a non-Spirit creature", effects.Creature(), effects.Not(effects.HasSubtype("Spirit")))),
			Targets:      effects.TargetCardInGraveyard("target creature card from your graveyard", effects.YouOwn(), effects.Creature()),
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := ctx.ClauseTarget(0)
				if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
					return nil
				}
				return effects.ReturnToHandThen(g, []uuid.UUID{t.ID}, ctx.ItemTail(vekoReturned))
			},
		}},
	})
}

// vekoReturned is the perpetual change, to a card that reached a hand. An
// on-disk key: never renamed, never reused.
var vekoReturned = effects.CardTail("veko-deaths-doorkeeper/returned", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	mods := append([]game.Mod{game.SetCreatureTypesMod(ctx.TextSubtype("Spirit"))}, game.SetBasePTMods(1, 1)...)
	return effects.PerpetuallyModifyCard(ctx, o.IDs[0], append(mods, game.GrantAbilitiesMod(vekoHybridCost))...)
})

// vekoHybridCost is the granted ability's key.
const vekoHybridCost = "veko-deaths-doorkeeper/hybrid-cost"
