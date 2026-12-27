package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldD028SharesTypeWithTheDead is Faces of the Past's "share a creature type with
// it": c shares a creature type with the creature that died, read as that
// creature last existed on the battlefield (CR 603.10a): its last-known
// subtypes, a changeling's every type included (CR 702.73a).
func OldD028SharesTypeWithTheDead(ev game.Event, c *game.Card) bool {
	deadHasAny := false
	for _, t := range ev.LastKnownSubtypes {
		if game.IsCreatureType(t) {
			deadHasAny = true
			break
		}
	}
	if ev.LastKnownAllCreatureTypes {
		for _, t := range c.Effective().Subtypes {
			if game.IsCreatureType(t) {
				return true
			}
		}
		return game.HasAllCreatureTypes(c)
	}
	if !deadHasAny {
		return false
	}
	if game.HasAllCreatureTypes(c) {
		return true
	}
	for _, t := range ev.LastKnownSubtypes {
		if game.IsCreatureType(t) && c.HasSubtype(t) {
			return true
		}
	}
	return false
}

// OldD028GuiltyConscience is "Whenever enchanted creature deals damage, this Aura
// deals that much damage to that creature": one trigger for all the damage
// the enchanted creature deals at one time (any target, combat or not). The amount and the
// creature are recorded as the trigger goes on the stack (CR 400.7).
func OldD028GuiltyConscience(label string) game.TriggeredAbility {
	t := On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.Amount > 0 && source.IsAttachedTo(ev.Source)
	}, label, func(g *game.Game, item *game.StackItem) error {
		obj := item.Params.Object
		if obj.ID == uuid.Nil || item.Params.Amount <= 0 || !OnBattlefield(g, obj.ID) || g.ObjectEpochForEffect(obj.ID) != obj.Epoch {
			return nil
		}
		return DealDamage{Source: item.SourceCardID, Target: obj.ID, Amount: item.Params.Amount}.Apply(NewContext(g, item))
	})
	t.AtBatchEnd = ThatMuchDamageDealtAtLeast(1)
	t.Build = BuildRecordingDamageAndItsSource(label)
	return t
}

// BuildRecordingDamageAndItsSource is a damage trigger's Build that records the
// amount of the damage and the object that dealt it as it was when the trigger
// went on the stack (CR 400.7): Aveline de Grandpré's counters, Guilty
// Conscience's damage back.
func BuildRecordingDamageAndItsSource(label string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Amount = ev.Amount
		item.Params.Object = game.ObjectRef{ID: ev.Source, Epoch: g.ObjectEpochForEffect(ev.Source)}
		return item
	}
}

// OldD028EnchantedCreatureIsTurnedFaceUp is Fatal Mutation's condition: the
// permanent the Aura is attached to was turned face up.
func OldD028EnchantedCreatureIsTurnedFaceUp(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventTurnedFaceUp && source.IsAttachedTo(ev.CardID)
}
