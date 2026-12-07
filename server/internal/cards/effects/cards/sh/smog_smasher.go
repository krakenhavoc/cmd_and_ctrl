package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Smog Smasher — Creature — Mutant Berserker {4}{R}, 4/4 (Alchemy:
// Aetherdrift, S82 GAP8 g059, seam S8-33, #6479):
//
//	"Menace
//	 Start your engines!
//	 Whenever one or more creatures you control deal combat damage to a
//	 player, conjure a duplicate of target nontoken creature into exile.
//	 Max speed — At the beginning of combat on your turn, put all cards
//	 exiled with this creature onto the battlefield. They gain haste.
//	 Sacrifice them at the beginning of the next end step."
//
// The duplicate is conjured into exile (S7-13's duplicate conjure, which
// lands in exile) and linked to the Smasher as the object it is (CR 607.2a,
// RelinkExiledWithForEffect), the S8-33 piece: "exiled with this creature"
// then reads it. The max speed trigger exists only while its controller has
// max speed (MaxSpeedTrigger), puts every card still exiled with this object
// onto the battlefield together under its owner's control (the conjurer),
// and each that entered gains haste (the only turn haste can matter is the
// one it entered, as Sneak Attack's) and is sacrificed at the beginning of
// the next end step if it is still that object (CR 603.7c). A Smasher that
// left the battlefield before the conjure resolved links the duplicate to an
// object that no longer exists, so it stays in exile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f8591213-b4ca-4a72-8727-26cf2081f63d",
		Name:            "Smog Smasher",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace", effects.StartYourEngines},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(nil,
					"Smog Smasher — conjure a duplicate of target nontoken creature into exile",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						id := effects.FirstLegalBattlefieldTarget(ctx)
						if id == uuid.Nil {
							return nil
						}
						ids, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneExile, game.KeyedTail{}, id)
						if err != nil {
							return err
						}
						if ref, ok := ctx.SourceRef(); ok {
							for _, c := range ids {
								g.RelinkExiledWithForEffect(c, game.PermissionCardRef(ref))
							}
						}
						return nil
					}),
				effects.TargetCreature("target nontoken creature", effects.Not(effects.IsTokenPredicate()))),
			effects.MaxSpeedTrigger(effects.AtBeginningOfYourCombat("Max speed — Smog Smasher puts all cards exiled with it onto the battlefield; they gain haste and are sacrificed at the next end step",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ref, ok := ctx.SourceRef()
					if !ok {
						return nil
					}
					var ids []uuid.UUID
					for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
						ids = append(ids, c.InstanceID)
					}
					if len(ids) == 0 {
						return nil
					}
					return effects.ReturnFromExileTogether{Targets: ids, ThenTail: smogSmasherEntered}.Apply(ctx)
				})),
		},
	})
}

// smogSmasherEntered is "They gain haste. Sacrifice them at the beginning of
// the next end step." for the cards that entered. An on-disk key: never
// renamed, never reused.
var smogSmasherEntered = effects.CardTail("then/s82-gap8-g059-smog-smasher-entered", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"haste"}, Label: "Smog Smasher — haste"}).Apply(ctx); err != nil {
			return err
		}
		if err := effects.SacrificeAtNextEndStep(ctx, id, "Smog Smasher"); err != nil {
			return err
		}
	}
	return nil
})
