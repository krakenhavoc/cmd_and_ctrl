package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d056_helpers.go — shared by the Morningtide gap batch d056 (#5592).

// OldD056CreatureOfTypeEntered is "whenever a <type> creature enters" (any
// controller): the entering permanent is a creature with the creature type,
// read as a word of the source's text (CR 612.2). The source itself counts
// only if it is a creature of the type.
func OldD056CreatureOfTypeEntered(subtype string) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.Kind != game.EventETB || ev.CardID == uuid.Nil {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype(subtype))
	}
}

// OldD056HasPlusOneCounter is "creature you control with a +1/+1 counter on
// it": the StaticAbility.AppliesTo of Bramblewood Paragon's trample, read live
// on every recompute.
func OldD056HasPlusOneCounter(target *game.Card, _ *game.Game, source *game.Card) bool {
	return target.IsCreature() && target.Controller == source.Controller && target.Counters[game.CounterPlusOne] > 0
}

// OldD056LandCardPutIntoYourGraveyard is "a land card is put into your
// graveyard from anywhere" (Countryside Crusher): a land card its controller
// owns arrives in a graveyard, from the library, the hand or the battlefield.
func OldD056LandCardPutIntoYourGraveyard(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.NewZone != game.ZoneGraveyard || ev.OldZone == game.ZoneGraveyard || ev.CardID == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsLand() && !c.IsToken() && c.Owner == source.Controller
}
