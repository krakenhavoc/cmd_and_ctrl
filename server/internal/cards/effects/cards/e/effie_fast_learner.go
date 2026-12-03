package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Effie, Fast Learner — Legendary Creature — Human Survivor {1}{G}{W}, 3/3
// (Alchemy: Duskmourn, S82 GAP7 batch f107, #6479):
//
//	"Enlist
//	 Survival — At the beginning of your second main phase, if Effie is
//	 tapped, put a +1/+1 counter on each tapped creature you control. Then
//	 seek a Survivor card with mana value less than or equal to the number
//	 of tapped creatures you control."
//
// Enlist is the engine keyword (CR 702.154). Survival is the shared
// intervening-"if" trigger (CR 603.4). The counters go on every tapped
// creature as the ability resolves; the number of tapped creatures is
// counted after that, which changes nothing (a counter taps nothing). The
// seek (seek.go, seam S7-03) is one Survivor card of mana value no
// greater than that number.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b0509fea-4850-4434-95f6-733fcfdd03bd",
		Name:            "Effie, Fast Learner",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordEnlist},
		Triggered: []game.TriggeredAbility{
			effects.Survival("Effie, Fast Learner — put a +1/+1 counter on each tapped creature you control, then seek a Survivor card with mana value less than or equal to the number of tapped creatures you control",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					var tapped []uuid.UUID
					for _, c := range ctx.Game.BattlefieldCardsForEffect() {
						if c.Controller == ctx.Controller() && c.IsCreature() && c.Tapped {
							tapped = append(tapped, c.InstanceID)
						}
					}
					for _, id := range tapped {
						if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					n := len(tapped)
					return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.HasSubtypeWord("Survivor") && c.ManaValue() <= n }}.Apply(ctx)
				}))),
		},
	})
}
