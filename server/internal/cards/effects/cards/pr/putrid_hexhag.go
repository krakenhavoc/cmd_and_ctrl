package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Putrid Hexhag — Creature — Goblin Warlock {1}{B}, 0/5 (Alchemy: Lorwyn
// Eclipsed, S82 GAP7 f122, #6479):
//
//	"Whenever one or more counters are put on this creature, target creature
//	 an opponent controls perpetually gains "When this creature dies, you lose
//	 2 life.""
//
// One trigger for each placement of counters of any kind on this creature
// (a placement that raised a total; a removal does not trigger). The target is
// a creature an opponent controls, chosen as the trigger goes on the stack. The
// quoted death trigger is a bundle this card registers (ADR 0093, S7-04), given
// to the creature's card, so it keeps it in every zone; "you" is whoever
// controls that creature as it dies (CR 603.10a). Its controller loses 2 life.
//
// No simplification.
const putridHexhagGrant = "putrid-hexhag/dies-lose-2-life"

func init() {
	const label = "Putrid Hexhag — target creature an opponent controls perpetually gains \"When this creature dies, you lose 2 life.\""
	effects.Register(effects.Spec{
		OracleID:     "17cd8d1b-0099-4f01-af2d-da5cd1faf116",
		Name:         "Putrid Hexhag",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: putridHexhagGrant,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisDies("When this creature dies, you lose 2 life.", effects.Do(effects.GainLife{Amount: -2})),
			},
			Text: "When this creature dies, you lose 2 life.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.CountersOnSelfOnly(effects.On(game.EventCounterPlaced, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return source != nil && ev.Target == source.InstanceID && effects.B33CountersPlacedDelta(ev, ev.Label, g) > 0
			}, label, effects.Do(effects.PerpetuallyModify{Target: 0, Mods: []game.Mod{game.GrantAbilitiesMod(putridHexhagGrant)}}))),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())),
		},
	})
}
