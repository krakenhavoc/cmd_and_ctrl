package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Better Offer — Sorcery {X}{U} (Alchemy: Kamigawa, S82 GAP7 f205, #6479):
//
//	"Put a random creature card with mana value X or less from target
//	 opponent's library onto the battlefield under your control. It
//	 perpetually has base power and toughness X/X and perpetually gains ward
//	 {1}."
//
// The card is chosen by the keyed pick stream among the creature cards of
// that library with mana value X or less, and enters under your control
// (its owner is still the opponent). Once it is there, it perpetually has
// base power and toughness X/X and gains ward {1} (S7-04: the ward trigger is
// a bundle this card registers, as Rimewall Protector's is). Nothing happens
// when no card qualifies.
//
// No simplification.
const (
	betterOfferWard = "better-offer/ward"
	betterOfferStep = "better-offer/put"
)

func init() {
	effects.Register(effects.Spec{
		OracleID:     "5e2c6c36-4bff-4479-b322-f13434b81ea3",
		Name:         "Better Offer",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		Grants: []effects.AbilityGrant{{
			Key:       betterOfferWard,
			Triggered: []game.TriggeredAbility{effects.Ward(effects.WardMana("{1}"), "ward {1}")},
			Text:      "Ward {1}",
		}},
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				legal := ctx.LegalTargets()
				if len(legal) == 0 {
					return nil
				}
				x := ctx.X()
				ids := effects.RandomLibraryCards(ctx, legal[0].ID, func(c game.Card) bool {
					v, ok := c.ParsedManaValue()
					return c.IsCreature() && ok && v <= x
				}, 1)
				if len(ids) == 0 {
					return nil
				}
				ctx.RecordStep(betterOfferStep, ids)
				return ctx.Game.PutCardsFromLibraryOntoBattlefieldKeyedForEffect(ids, game.LibraryEntryOptions{Controller: ctx.Controller()}, game.KeyedTail{})
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				rec := ctx.StepRecord(betterOfferStep)
				if len(rec.IDs) == 0 {
					return nil
				}
				x := ctx.X()
				mods := append(game.SetBasePTMods(x, x), game.GrantAbilitiesMod(betterOfferWard))
				return effects.PerpetuallyModifyCard(ctx, rec.IDs[0], mods...)
			}),
		),
	})
}
