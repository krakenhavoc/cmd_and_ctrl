package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ricochet — Enchantment {R} (Unglued, S82 GAP9 h010, seam S9-03, #6479):
//
//	"Whenever a player casts a spell that targets a single player, each
//	 player rolls a six-sided die. Change the target of that spell to the
//	 player with the lowest result. Reroll to break ties, if necessary."
//
// The trigger reads the spell as it is cast: its targets name exactly one
// different object or player, a player (CR 115.9c's "targets only"). As it
// resolves, S9-03's contested roll (game/dice_contested.go) has each player
// roll a d6 through the one dice door in turn order from the active player,
// the players tied for the lowest rolling again among themselves until one
// is lowest. Then the spell's target is changed to that player (CR 115.7a):
// nothing changes when the spell has left the stack, no longer targets a
// single player, already targets that player, or that player is not a legal
// target for it. The rolls are made whatever happened to the spell.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6fef4204-8fa8-4225-96c7-2394ed3a9ed5",
		Name:         "Ricochet",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, ricochetSpellTargetsASinglePlayer,
				"Ricochet — each player rolls a d6; the spell's target becomes the player with the lowest result",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					spell := item.Trigger.Event.CardID
					return g.RollEachPlayerForLowestForEffect(item.SourceCardID, 6, game.KeyedTail{
						Ref: ricochetRetarget, Player: item.Controller, Source: item.SourceCardID, Carry: []uuid.UUID{spell},
					})
				}),
		},
	})
}

// ricochetSpellTargetsASinglePlayer is "a player casts a spell that targets
// a single player".
func ricochetSpellTargetsASinglePlayer(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast {
		return false
	}
	sole, ok := g.StackItemSoleTargetForEffect(ev.CardID)
	return ok && sole.Kind == game.TargetPlayer
}

// ricochetRetarget changes the spell's target to the lowest roller. An
// on-disk key.
var ricochetRetarget = game.RegisterTail("dice/ricochet-retarget", func(g *game.Game, o game.TailOutcome) error {
	if len(o.IDs) != 1 || len(o.Tail.Carry) != 1 {
		return nil
	}
	g.ChangeSoleTargetToPlayerForEffect(o.Tail.Carry[0], o.Tail.Player, o.Tail.Source, o.IDs[0])
	return nil
})
