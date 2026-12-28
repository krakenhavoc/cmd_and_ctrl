package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wall of Caltrops — Creature — Wall {1}{W}, 2/1 (Legends, S82 OLD batch 875, #5639):
//
//	"Defender
//	 Whenever this creature blocks a creature, if at least one other Wall creature is
//	 blocking that creature and no non-Wall creatures are blocking that creature, this
//	 creature gains banding until end of turn."
//
// One trigger per attacker blocked (CR 509.3b). An intervening "if" (CR 603.4) over the
// blockers of that attacker, read as the block is declared and again as the trigger
// resolves: every blocker is a Wall and one of them is another Wall. Banding is
// Helm of Chatzuk's grant (ADR 0224).
func init() {
	const label = "Wall of Caltrops — it gains banding until end of turn"
	blockersAreOnlyWalls := func(g *game.Game, viewer, source, attacker uuid.UUID) bool {
		others := 0
		for _, c := range g.BattlefieldCardsForEffect() {
			if !g.SeesForEffect(viewer, &c) {
				continue
			}
			if !c.IsCreature() || !c.IsBlockingAttacker(attacker) {
				continue
			}
			if !c.HasSubtypeWord("Wall") {
				return false
			}
			if c.InstanceID != source {
				others++
			}
		}
		return others > 0
	}
	t := effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return effects.B28SelfBlocked(ev, source) && blockersAreOnlyWalls(g, source.Controller, source.InstanceID, ev.Target)
	}, label, effects.Do(effects.GrantKeywordUntilEOT{Keywords: []string{game.KeywordBanding}, Label: label}))
	t.Effect = func(g *game.Game, item *game.StackItem) error {
		if !effects.SourceIsStillThisPermanent(g, item) {
			return nil
		}
		return effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{game.KeywordBanding}, Label: label}.Apply(effects.NewContext(g, item))
	}
	effects.Register(effects.Spec{
		OracleID:        "20fa17d4-9c3e-470b-9993-a4a2799e33d1",
		Name:            "Wall of Caltrops",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{Name: "another Wall and no non-Wall is blocking that creature", Test: func(ctx *effects.Context) bool {
				if ctx.Item == nil || ctx.Item.Trigger == nil {
					return true
				}
				return blockersAreOnlyWalls(ctx.Game, ctx.Controller(), ctx.Source(), ctx.Item.Trigger.Event.Target)
			}}, t),
		},
	})
}
