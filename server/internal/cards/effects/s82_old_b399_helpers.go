package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82OldB399PumpEnchanted is "Enchanted creature gets +p/+t until end of turn"
// for an Aura's own activated ability named `name`: the boost goes to the
// creature the Aura is attached to as it resolves, and nothing happens if it is
// no longer attached (CR 608.2b).
func S82OldB399PumpEnchanted(name string, power, toughness int) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		host := EnchantedCreatureOf(ctx)
		if host == uuid.Nil {
			return nil
		}
		return BoostUntilEOT{Target: host, Power: power, Toughness: toughness, Label: name + " — " + boostWords(power, toughness) + " until end of turn"}.Apply(ctx)
	}
}

// boostWords words a boost as "+1/+0".
func boostWords(power, toughness int) string {
	sign := func(n int) string {
		if n < 0 {
			return "-" + strconv.Itoa(-n)
		}
		return "+" + strconv.Itoa(n)
	}
	return sign(power) + "/" + sign(toughness)
}

// s82OldB399EnchantedEquipmentHost is the creature that the Equipment the
// resolving Aura enchants is attached to, each link read as it is or as it last
// existed (CR 608.2h, #9113). uuid.Nil when there is none to act on.
func s82OldB399EnchantedEquipmentHost(g *game.Game, item *game.StackItem) uuid.UUID {
	equipment, ok := LastAttachedObject(g, item)
	if !ok {
		return uuid.Nil
	}
	ref, ok := lastAttachedObjectOf(g, equipment)
	if !ok {
		return uuid.Nil
	}
	host := liveObject(g, ref)
	if host == nil || !host.IsCreature() {
		return uuid.Nil
	}
	return host.InstanceID
}

// S82OldB399EquipmentIsOnACreature is Artificer's Hex's intervening "if
// enchanted Equipment is attached to a creature".
func S82OldB399EquipmentIsOnACreature(ctx *Context) bool {
	return s82OldB399EnchantedEquipmentHost(ctx.Game, ctx.Item) != uuid.Nil
}

// S82OldB399DestroyEnchantedEquipmentsCreature is "destroy that creature": the
// creature the enchanted Equipment is attached to as the ability resolves.
func S82OldB399DestroyEnchantedEquipmentsCreature(g *game.Game, item *game.StackItem) error {
	host := s82OldB399EnchantedEquipmentHost(g, item)
	if host == uuid.Nil {
		return nil
	}
	return DestroyTarget{Target: host}.Apply(NewContext(g, item))
}
