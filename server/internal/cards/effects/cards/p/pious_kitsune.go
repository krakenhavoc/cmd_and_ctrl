package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pious Kitsune — Creature — Fox Cleric {2}{W}, 1/2 (Champions of Kamigawa, S82 OLD
// gap batch d116, #5603):
//
//	"At the beginning of your upkeep, put a devotion counter on this creature. Then
//	 if a creature named Eight-and-a-Half-Tails is on the battlefield, you gain 1
//	 life for each devotion counter on this creature.
//	 {T}, Remove a devotion counter from this creature: You gain 1 life."
//
// The upkeep trigger is one instruction: the counter first, then the life read off
// the counters it has now (CR 608.2h if it has left), when any player's creature
// named Eight-and-a-Half-Tails is on the battlefield. The activation pays its tap
// and the counter as costs, so it can be activated once per counter, and needs the
// Kitsune free of summoning sickness (CR 302.6).
//
// No simplification.
func init() {
	const (
		name    = "Pious Kitsune"
		counter = "devotion"
	)
	effects.Register(effects.Spec{
		OracleID:     "58c33104-2406-4849-88f3-d629e433aca0",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(name+" — put a devotion counter on this creature, then gain 1 life for each if a creature named Eight-and-a-Half-Tails is on the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.AddCounter{Target: item.SourceCardID, Kind: counter, N: 1}).Apply(ctx); err != nil {
						return err
					}
					if !effects.AnyCreatureNamedOnBattlefield(g, "Eight-and-a-Half-Tails") {
						return nil
					}
					return effects.GainLife{Amount: effects.CountersOnThisAsItResolves(counter)(ctx)}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Remove a devotion counter from this creature: You gain 1 life.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.TapCost(), effects.RemoveCountersFromThis(counter, 1)),
			Effect:  effects.Do(effects.GainLife{Amount: 1}),
		}},
	})
}
