package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// coststorm.go — coststorm (Friarball, Mystery Booster 2 playtest; S82
// #6479):
//
//	"When you cast this spell, copy it for each different mana value among
//	 other spells and lands you've played this turn."
//
// Storm's trigger (storm.go) with game.CoststormCountForEffect's count in
// place of the storm count: read as the trigger resolves, off the turn's
// record, and the copies made from last-known information if the spell
// has left the stack (CR 608.2h), with new targets offered as storm
// offers them.

// KeywordCoststorm is the machine-readable name of the trigger.
const KeywordCoststorm = "coststorm"

const coststormKey = "coststorm"

// Coststorm is the keyword on the card that has it.
func Coststorm() game.TriggeredAbility {
	return game.TriggeredAbility{
		Keyword:   KeywordCoststorm,
		FromStack: true,
		Key:       coststormKey,
		Watches:   []game.EventKind{game.EventCast},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.CardID == source.InstanceID
		},
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
			item := stormItem(source.Name, ev.Actor, source.InstanceID)
			item.Label = source.Name + " — coststorm"
			return item
		},
		Effect: coststormEffect,
	}
}

// coststormEffect copies the spell the item names once for each
// different mana value among the other spells and lands its controller
// played this turn.
func coststormEffect(g *game.Game, item *game.StackItem) error {
	n := g.CoststormCountForEffect(item.Controller, item.SourceCardID)
	if n <= 0 {
		return nil
	}
	return CopySpell{
		StackID:          item.SourceCardID,
		Controller:       item.Controller,
		Count:            n,
		ChooseNewTargets: true,
		FromLastKnown:    true,
	}.Apply(NewContext(g, item))
}
