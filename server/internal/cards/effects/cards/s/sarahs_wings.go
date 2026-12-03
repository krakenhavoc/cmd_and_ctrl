package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sarah's Wings — Tribal Instant — Angel {W} (Mystery Booster 2 playtest, S82 gap7 batch f042, #6479):
//
//	"Target creature or player gains flying until end of turn. (Players with flying can't be dealt
//	 damage by creatures without flying.)"
//
// A creature gains the ordinary layer-6 flying until end of turn. A player gains the player-level
// "flying" token (game.KeywordFlying) for the turn, and the engine's damage prevention reads it:
// damage from a creature without flying is prevented (game.playerFlyingPreventsDamageLocked), while
// a spell's damage and a flying creature's still land. Either way the target is read as the spell
// resolves; one that left or became illegal makes the spell do nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b87f22f5-bb31-4cb1-8cfd-95ad32fda892",
		Name:         "Sarah's Wings",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "flying")), game.AnswerCombatGrant),
		Targets:      effects.TargetCreatureOrPlayer("target creature or player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, ref := range ctx.LegalTargets() {
				switch ref.Kind {
				case game.TargetPlayer:
					if ref.ID == uuid.Nil {
						continue
					}
					return effects.GainPlayerKeyword{
						Player:   ref.ID,
						Keyword:  game.KeywordFlying,
						Label:    "Sarah's Wings — flying until end of turn",
						Duration: effects.DurationUntilEndOfTurn(ctx),
					}.Apply(ctx)
				case game.TargetCard:
					return effects.GrantKeywordUntilEOT{
						Target: ref.ID, Keywords: []string{"flying"},
						Label: "Sarah's Wings — flying until end of turn",
					}.Apply(ctx)
				}
			}
			return nil
		},
	})
}
