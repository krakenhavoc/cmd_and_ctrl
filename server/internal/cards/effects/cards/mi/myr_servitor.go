package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Myr Servitor — Artifact Creature — Myr {1}, 1/1 (Fifth Dawn, #5604):
//
//	"At the beginning of your upkeep, if this creature is on the
//	 battlefield, each player returns all cards named Myr Servitor from
//	 their graveyard to the battlefield."
//
// The intervening "if" (CR 603.4) is the trigger's own source, already on
// the battlefield. Every player's graveyard is read as it resolves, and every
// card named Myr Servitor in it enters at once under its owner's control
// (the player returning it).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b6a50858-a013-4703-a9d7-5b69ef9bd9ae",
		Name:         "Myr Servitor",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Myr Servitor — each player returns all cards named Myr Servitor from their graveyard to the battlefield", myrServitorReturn),
		},
	})
}

func myrServitorReturn(g *game.Game, item *game.StackItem) error {
	if !effects.OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	var entries []game.BatchEntry
	for _, seat := range g.Seats {
		if seat == nil || seat.Eliminated || seat.Graveyard == nil {
			continue
		}
		for _, c := range seat.Graveyard.Cards {
			if c.Name == "Myr Servitor" && !c.IsToken() {
				entries = append(entries, game.BatchEntry{CardID: c.InstanceID, From: game.ZoneGraveyard})
			}
		}
	}
	if len(entries) == 0 {
		return nil
	}
	return g.PutOntoBattlefieldTogetherKeyedForEffect(entries, game.ZoneEntryOptions{}, game.KeyedTail{})
}
