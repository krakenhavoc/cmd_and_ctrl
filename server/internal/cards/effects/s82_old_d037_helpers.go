package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d037_helpers.go — shared pieces of the Legions cards in gap batch
// d037 (#5609, S82): "whenever a <type> enters" for any player's creature,
// "another creature enters", and a count of one creature type on the
// battlefield.

// OldD037AnyCreatureOfTypeEntered is "Whenever a <subtype> enters": any
// player's creature of that type, token or card, itself included. The type is
// a word of the source's text (CR 612.2).
func OldD037AnyCreatureOfTypeEntered(subtype string) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.Kind != game.EventETB {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsCreature() && OnBattlefield(g, ev.CardID) && c.HasSubtype(source.TextSubtype(subtype))
	}
}

// OldD037AnotherCreatureEntered is "Whenever another creature enters": any
// player's creature other than the source.
func OldD037AnotherCreatureEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventETB || ev.CardID == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && OnBattlefield(g, ev.CardID)
}

// OldD037CreaturesOfTypeOnBattlefield counts every creature of `subtype` on
// the battlefield (any controller), reading the type through the source's text.
func OldD037CreaturesOfTypeOnBattlefield(g *game.Game, source uuid.UUID, subtype string) int {
	src, ok := g.LookupCardForEffect(source)
	if !ok {
		return 0
	}
	word := src.TextSubtype(subtype)
	// CR 801.11 (#9490): the source's controller sees only the creatures
	// within its range of influence.
	return CountSeenOnBattlefield(g, src.Controller, func(c game.Card) bool {
		return c.IsCreature() && c.HasSubtype(word)
	})
}

// OldD037NoOpponentControlsACreature is "as long as no opponent controls a
// creature", judged continuously.
func OldD037NoOpponentControlsACreature(g *game.Game, source *game.Card) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsCreature() && g.IsOpponent(source.Controller, c.Controller) {
			return false
		}
	}
	return true
}
