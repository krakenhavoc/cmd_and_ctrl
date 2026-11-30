package effects

import (
	"encoding/binary"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b860_helpers.go — S82 OLD batch 860 (The Dark, Auras, #5638).

// OldB860CarryOf is an object as a prompt's plain data: its id, then its CR 400.7
// epoch packed into an id-shaped value, so a keyed answer can tell the same
// permanent from one that left and came back.
func OldB860CarryOf(ref game.ObjectRef) []uuid.UUID {
	var epoch uuid.UUID
	binary.BigEndian.PutUint64(epoch[:8], uint64(ref.Epoch))
	return []uuid.UUID{ref.ID, epoch}
}

// OldB860RefOf reads back what OldB860CarryOf wrote; false for a short carry.
func OldB860RefOf(carry []uuid.UUID) (game.ObjectRef, bool) {
	if len(carry) < 2 || carry[0] == uuid.Nil {
		return game.ObjectRef{}, false
	}
	return game.ObjectRef{ID: carry[0], Epoch: int(binary.BigEndian.Uint64(carry[1][:8]))}, true
}

// OldB860EnchantedHost is the permanent the resolving Aura's trigger is about:
// the permanent the Aura is attached to now, as the object it is (CR 400.7), and
// the upkeep's player, who owns the choice. False when the Aura enchants nothing
// on the battlefield or the trigger carries no player.
func OldB860EnchantedHost(g *game.Game, item *game.StackItem) (game.ObjectRef, uuid.UUID, bool) {
	if item == nil || item.Trigger == nil || item.Trigger.Event.Actor == uuid.Nil {
		return game.ObjectRef{}, uuid.Nil, false
	}
	aura, ok := NewContext(g, item).SourcePermanent()
	if !ok || aura.AttachedTo.Kind != game.TargetCard {
		return game.ObjectRef{}, uuid.Nil, false
	}
	ref, ok := g.PermanentRefForEffect(aura.AttachedTo.ID)
	return ref, item.Trigger.Event.Actor, ok
}

// OldB860StillThat reports whether `ref` is still on the battlefield as the same
// object (CR 400.7).
func OldB860StillThat(g *game.Game, ref game.ObjectRef) bool {
	c, ok := g.LookupCardForEffect(ref.ID)
	return ok && OnBattlefield(g, ref.ID) && c.ObjectEpoch == ref.Epoch
}

// OldB860GoblinsGetWhileEnchantingABasicMountain is "As long as enchanted land is a
// basic Mountain, Goblin creatures get +P/+T" (Goblin Caves, Goblin Shrine): a
// layer 7c modify over every Goblin creature, whoever controls it, that applies
// only while the Aura's host is a basic land with the Mountain subtype.
func OldB860GoblinsGetWhileEnchantingABasicMountain(power, toughness int, label string) game.StaticAbility {
	return game.StaticAbility{
		Label:    label,
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			if !target.IsCreature() || !Subtype("Goblin")(g, source.Controller, *target) {
				return false
			}
			host := g.AttachedHostOf(source)
			return host != nil && IsBasicLandOfAnySubtype("Mountain")(*host)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power += power
			c.Toughness += toughness
		},
	}
}

// OldB860VenomTrigger is "Whenever enchanted creature blocks or becomes blocked by a
// non-Wall creature, destroy the other creature at end of combat" (Venom): one
// trigger for each blocker-attacker pair the enchanted creature is in, which
// records the other creature as the object it was (CR 400.7) and, as it
// resolves, schedules its destruction for the beginning of the end of combat step
// (CR 511.2). The creature's Wall-ness is read through the layered view.
func OldB860VenomTrigger(label string) game.TriggeredAbility {
	other := func(ev game.Event, source *game.Card) uuid.UUID {
		switch {
		case source.IsAttachedTo(ev.CardID):
			return ev.Target
		case source.IsAttachedTo(ev.Target):
			return ev.CardID
		}
		return uuid.Nil
	}
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventBlock},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			foe := other(ev, source)
			if foe == uuid.Nil {
				return false
			}
			c, ok := g.LookupCardForEffect(foe)
			return ok && c.IsCreature() && !c.HasSubtypeWord("Wall")
		},
		Key: label,
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Object = DamagedCreatureRef(g, other(ev, source))
			return item
		},
		Effect: ScheduleDestroyRecordedObjectAtEndOfCombat(label),
	}
}
