package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// that_creature_in_a_block.go — "whenever this creature blocks or becomes
// blocked by a creature, <do something to> that creature": the other
// creature of an EventBlock pair, as the OBJECT that was in the block. A
// card that died and came back while the trigger waited keeps its instance
// ID but is a new object (CR 400.7), so naming it by ID alone acts on a
// creature that never blocked or was blocked.
//
// The blocker is the event's CardID, so the trigger's own snapshot
// (TriggerContext.Object) holds its epoch. The attacker is the event's
// Target, which nothing snapshots: a trigger that can fire with this
// creature blocking wraps itself in PinBlockFoe. An EventBecomesBlocked
// names the attacker in CardID as well, so it needs no pin.

// PinBlockFoe makes a block trigger record the other creature of the pair,
// epoch included, as it is put on the stack.
func PinBlockFoe(t game.TriggeredAbility) game.TriggeredAbility {
	label := t.Key
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		if foe := SkewerSlingerFoe(ev, source.InstanceID); foe != uuid.Nil {
			item.Params.Object = DamagedCreatureRef(g, foe)
		}
		return item
	}
	return t
}

// blockFoeRef names that creature. An item from a restore point written
// before the pin falls back to the card as it is now.
func blockFoeRef(g *game.Game, item *game.StackItem) (game.ObjectRef, bool) {
	if item == nil || item.Trigger == nil {
		return game.ObjectRef{}, false
	}
	foe := SkewerSlingerFoe(item.Trigger.Event, item.SourceCardID)
	switch {
	case foe == uuid.Nil:
		return game.ObjectRef{}, false
	case item.Trigger.Object != nil && item.Trigger.Object.ID == foe:
		return item.Trigger.Object.Ref(), true
	case item.Params.Object.ID == foe:
		return item.Params.Object, true
	}
	return g.PermanentRefForEffect(foe)
}

// BlockFoeInfo is that creature to READ: as it is now, or as it last existed
// on the battlefield (CR 608.2h).
func BlockFoeInfo(g *game.Game, item *game.StackItem) (game.PermanentInfo, bool) {
	ref, ok := blockFoeRef(g, item)
	if !ok {
		return game.PermanentInfo{}, false
	}
	return g.PermanentForEffect(ref)
}

// BlockFoeHere is that creature to ACT ON: false once it has left the
// battlefield, whether or not its card is back.
func BlockFoeHere(g *game.Game, item *game.StackItem) (uuid.UUID, bool) {
	ref, ok := blockFoeRef(g, item)
	if !ok || !OnBattlefield(g, ref.ID) || g.ObjectEpochForEffect(ref.ID) != ref.Epoch {
		return uuid.Nil, false
	}
	return ref.ID, true
}

// TriggeringPermanentHere is the permanent the trigger's event named, to act
// on: false once that object has left the battlefield (CR 400.7).
func TriggeringPermanentHere(g *game.Game, item *game.StackItem) (uuid.UUID, bool) {
	info, ok := NewContext(g, item).TriggeringPermanent()
	if !ok || info.Left {
		return uuid.Nil, false
	}
	return item.Trigger.Object.ID, true
}

// payloadPermanentHere is the permanent an each-condition fired this delayed
// trigger for, to act on: false once that object has left the battlefield
// (CR 603.7c, 400.7).
func payloadPermanentHere(ctx *Context) (uuid.UUID, bool) {
	ref, ok := PayloadObject(ctx)
	if !ok || !OnBattlefield(ctx.Game, ref.ID) || ctx.Game.ObjectEpochForEffect(ref.ID) != ref.Epoch {
		return uuid.Nil, false
	}
	return ref.ID, true
}
