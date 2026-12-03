package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skanos, White Dragon Vassal — Legendary Creature — Dragon Ranger
// {4}{G}{W}, 4/4 (Baldur's Gate Heroes, Alchemy):
//
//	"Lifelink
//	 Whenever Skanos, White Dragon Vassal attacks, another target attacking
//	 creature gains lifelink and gets +X/+0 until end of turn, where X is
//	 Skanos's power."
//
// The attack trigger targets another attacking creature as it goes on the
// stack. X is Skanos's power as the trigger resolves, or its last-known power
// if it has left (CR 608.2h); a target that is gone by resolution gets nothing
// (CR 608.2b). (The same trigger as gap7 batch f089's Skanos Vassals; the
// roll-up folds this into OldF089SkanosAttack.)
//
// No simplification.
func init() {
	const label = "Skanos, White Dragon Vassal — another target attacking creature gains lifelink and gets +X/+0 until end of turn"
	attack := effects.WheneverThisAttacks(label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		target := effects.FirstLegalBattlefieldTarget(ctx)
		if target == uuid.Nil {
			return nil
		}
		if err := (effects.GrantKeywordUntilEOT{Target: target, Keywords: []string{"lifelink"}, Label: label}).Apply(ctx); err != nil {
			return err
		}
		if x := max(effects.SourcePowerNow(ctx), 0); x > 0 {
			return effects.BoostUntilEOT{Target: target, Power: x, Label: label}.Apply(ctx)
		}
		return nil
	})
	attack.Targets = effects.Another(effects.TargetCreature("another target attacking creature", effects.AttackingCreature()))
	effects.Register(effects.Spec{
		OracleID:        "a5452a30-0661-4631-9620-cf669371a7aa",
		Name:            "Skanos, White Dragon Vassal",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Triggered:       []game.TriggeredAbility{attack},
	})
}
