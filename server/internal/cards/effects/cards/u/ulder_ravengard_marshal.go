package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ulder Ravengard, Marshal — Legendary Creature — Human Noble Soldier
// {1}{R}{W}, 3/3 (Alchemy Horizons: Baldur's Gate; S82 GAP7 batch f191,
// #6479):
//
//	"When Ulder Ravengard, Marshal enters the battlefield, another target
//	 nontoken creature you control gains double team until end of turn.
//	 Whenever Ulder Ravengard attacks, conjure a duplicate of another target
//	 nontoken attacking creature into your hand."
//
// The enters trigger is Liara of the Flaming Fist's grant of double team
// (S7-15's keyword, read from the layered list), so a creature it was
// granted to triggers double team as it attacks this turn. The attack
// trigger is S7-13's ConjureDuplicates: a new card in the controller's hand
// with the creature's printed characteristics and perpetual changes. Both
// targets exclude Ulder (ExcludeSource) and tokens; the second may be any
// player's attacking creature, as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "56fb41b6-90dd-4917-8c5d-8d9308f2c972",
		Name:         "Ulder Ravengard, Marshal",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Ulder Ravengard, Marshal — another target nontoken creature you control gains double team until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id := effects.FirstLegalBattlefieldTarget(ctx)
					if id == uuid.Nil {
						return nil
					}
					return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{game.KeywordDoubleTeam}, Label: "Ulder Ravengard, Marshal — double team"}.Apply(ctx)
				}),
				effects.Another(effects.TargetCreature("another target nontoken creature you control", effects.YouControl(), effects.Not(effects.IsTokenPredicate())))),
			effects.Targeting(effects.WheneverThisAttacks("Ulder Ravengard — conjure a duplicate of another target nontoken attacking creature into your hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id := effects.FirstLegalBattlefieldTarget(ctx)
					if id == uuid.Nil {
						return nil
					}
					_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, game.KeyedTail{}, id)
					return err
				}),
				effects.Another(effects.TargetCreature("another target nontoken attacking creature", effects.AttackingCreature(), effects.Not(effects.IsTokenPredicate())))),
		},
	})
}
