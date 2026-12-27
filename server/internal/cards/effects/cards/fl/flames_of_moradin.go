package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Flames of Moradin — Sorcery {2}{R}{R} (Alchemy Horizons: Baldur's Gate, S82
// GAP8 g006, #6479):
//
//	"Destroy up to three target artifacts. Conjure a duplicate of each
//	 nontoken artifact destroyed this way into your hand. The duplicates
//	 perpetually gain 'You may pay {R} rather than pay this spell's mana
//	 cost' and 'At the beginning of your end step, sacrifice this artifact.'"
//
// One simultaneous destruction; the duplicates are made from the cards that
// were destroyed (a regenerated or indestructible artifact was not), each a
// new card with the destroyed card's printed characteristics and perpetual
// changes (S7-13). The two gained abilities are one bundle this card
// registers (ADR 0093), granted perpetually: the {R} is the duplicate's own
// alternative cost wherever it is cast from (S8-02), and the end-step
// sacrifice works on the battlefield.
//
// No simplification.
func init() {
	const key = "flames-of-moradin/red-and-sacrifice"
	gain := effects.PerpetualOnDuplicates("flames-of-moradin/duplicates", func(*effects.Context) []game.Mod {
		return []game.Mod{game.GrantAbilitiesMod(key)}
	})
	destroyed := effects.CardTail("flames-of-moradin/destroyed", func(ctx *effects.Context, o game.TailOutcome) error {
		var ids []uuid.UUID
		for _, id := range o.IDs {
			if c, ok := ctx.Game.LookupCardForEffect(id); ok && !effects.IsToken(c) {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			return nil
		}
		_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, ctx.Tail(gain), ids...)
		return err
	})
	effects.Register(effects.Spec{
		OracleID:     "a07b3aa8-9240-4ec6-918e-7e1ae719904c",
		Name:         "Flames of Moradin",
		Purpose:      game.Purpose{EmptyWhen: game.EmptyWithoutTargets},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("up to three target artifacts", effects.Artifact()).WithCount(0, 3),
		Grants: []effects.AbilityGrant{{
			Key:                  key,
			SelfAlternativeCosts: []game.GrantedAlternativeCost{effects.Gap8PayRatherThan("perpetual-flames-of-moradin-red", "{R}")},
			Triggered: []game.TriggeredAbility{
				effects.AtYourEndStep("Flames of Moradin's gift — sacrifice this artifact", effects.SacrificeThisPermanentAtYourEndStep),
			},
			Text: "You may pay {R} rather than pay this spell's mana cost. At the beginning of your end step, sacrifice this artifact.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			var ids []uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					ids = append(ids, t.ID)
				}
			}
			if len(ids) == 0 {
				return nil
			}
			return ctx.Game.DestroyPermanentsKeyedForEffect(ids, ctx.Tail(destroyed))
		},
	})
}
