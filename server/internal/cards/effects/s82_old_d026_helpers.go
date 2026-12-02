package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldD026ACreatureYouControlOfTypeBecameATarget is Daru Spiritualist's "whenever
// a Cleric creature you control becomes the target of a spell or ability": the
// creature is read as it stands when the event is seen. The type word is read
// off the source's text (CR 612.2).
func OldD026ACreatureYouControlOfTypeBecameATarget(word string) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.Kind != game.EventBecomesTarget || source == nil {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsCreature() && c.Controller == source.Controller && c.HasSubtype(source.TextSubtype(word))
	}
}

// OldD026PumpTheTargetedCreature is the body of "it gets +0/+2 until end of
// turn": the creature named by the event, as the object it was when the trigger
// went on the stack (CR 400.7). A creature that has left is skipped.
func OldD026PumpTheTargetedCreature(label string, power, toughness int) game.TriggeredAbility {
	t := On(game.EventBecomesTarget, nil, label, func(g *game.Game, item *game.StackItem) error {
		obj := item.Params.Object
		if obj.ID == uuid.Nil || !OnBattlefield(g, obj.ID) || g.ObjectEpochForEffect(obj.ID) != obj.Epoch {
			return nil
		}
		return BoostUntilEOT{Target: obj.ID, Power: power, Toughness: toughness, Label: label}.Apply(NewContext(g, item))
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}
