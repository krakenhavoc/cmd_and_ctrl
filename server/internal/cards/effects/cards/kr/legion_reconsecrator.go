package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Legion Reconsecrator — Creature — Vampire Soldier {2}{B}, 3/2 (Alchemy:
// The Lost Caverns of Ixalan; S82 GAP7 batch f185, #6479):
//
//	"Whenever Legion Reconsecrator attacks, exile up to one target creature
//	 card from a graveyard. If you do, conjure a duplicate of it into your
//	 graveyard. The duplicate perpetually becomes a black Skeleton with base
//	 power and toughness 3/1 in addition to its other colors and types.
//	 When Legion Reconsecrator dies, return another target creature card with
//	 power or toughness 1 from your graveyard to the battlefield."
//
// The attack trigger exiles through ExileTarget's keyed tail, so "if you
// do" is the card arriving in exile (a cancelled exile conjures nothing).
// The duplicate (S7-13, ConjureDuplicates) is the exiled card's own
// printed card and perpetual changes, conjured into the controller's
// graveyard; its perpetual change (S7-04) is the duplicate's keyed tail.
// The dies trigger's "power or toughness 1" reads the card's
// characteristics in the graveyard, perpetual changes included, so a
// Skeleton duplicate (3/1) is a legal target.
//
// No simplification.
func init() {
	attack := effects.Targeting(
		effects.WheneverThisAttacks("Legion Reconsecrator — exile up to one creature card from a graveyard and conjure a Skeleton duplicate", func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			return effects.ExileTarget{Target: t.ID, ThenTail: ctx.Tail(legionReconsecratorExiled)}.Apply(ctx)
		}),
		effects.TargetCardInGraveyard("up to one target creature card from a graveyard", effects.Creature()).WithCount(0, 1),
	)
	dies := effects.Targeting(
		effects.WhenThisDies("Legion Reconsecrator — return another creature card with power or toughness 1 to the battlefield", effects.HobB8ReturnTargetGraveyardCardToBattlefield),
		effects.Another(effects.TargetCardInGraveyard("another target creature card with power or toughness 1 from your graveyard",
			effects.YouOwn(), effects.Creature(), effects.PowerOrToughnessIs(1))),
	)
	effects.Register(effects.Spec{
		OracleID:     "d2e98c8e-dd2a-4358-81e4-15cb287ea143",
		Name:         "Legion Reconsecrator",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{attack, dies},
	})
}

// legionReconsecratorExiled is "If you do, conjure a duplicate of it into
// your graveyard": told the exiled card when it reached exile. An on-disk
// key.
var legionReconsecratorExiled = effects.CardTail("s82-gap7-f185/legion-reconsecrator-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if !effects.OneWentThisWay(o) {
		return nil
	}
	_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneGraveyard, ctx.Tail(legionReconsecratorSkeleton), o.IDs[0])
	return err
})

// legionReconsecratorSkeleton is "The duplicate perpetually becomes a
// black Skeleton with base power and toughness 3/1 in addition to its
// other colors and types". An on-disk key.
var legionReconsecratorSkeleton = effects.PerpetualOnDuplicates("s82-gap7-f185/legion-reconsecrator-skeleton", func(ctx *effects.Context) []game.Mod {
	return append([]game.Mod{game.AddColorsMod(ctx.TextColors("B")...), game.AddSubtypesMod(ctx.TextSubtypes("Skeleton")...)},
		game.SetBasePTMods(3, 1)...)
})
