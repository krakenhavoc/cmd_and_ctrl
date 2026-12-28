package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b875_helpers.go — shared pieces for Legends, S82 OLD batch 875
// (#5639).

// oldB875PreventAllDamageToThisFrom is a standing CR 615 prevention of all damage
// dealt to the permanent that has it by creatures `from` admits, judged as the
// damage would be dealt, combat damage or not.
func oldB875PreventAllDamageToThisFrom(label string, from func(g *game.Game, wall *game.Card, source uuid.UUID) bool) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,                     // CR 615.1a
		PreventionNames: game.PreventionNamesBoth, // CR 801.13b
		PreventsAll:     true,
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageTarget != src.InstanceID || ev.Source == uuid.Nil {
				return false
			}
			return from(g, src, ev.Source)
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.Cancel()
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
		Label:      label,
	}
}

// OldB875PreventDamageFromCreaturesItsBlocking is "Prevent all damage that would be
// dealt to this creature by creatures it's blocking" (Wall of Vapor): the damage's
// source is an attacker the permanent is blocking right now (CR 509.1g).
func OldB875PreventDamageFromCreaturesItsBlocking(label string) game.ReplacementEffect {
	r := oldB875PreventAllDamageToThisFrom(label, func(_ *game.Game, wall *game.Card, source uuid.UUID) bool {
		return wall.IsBlockingAttacker(source)
	})
	r.Label = label
	return r
}

// OldB875PreventDamageFromEnchantedCreatures is "Prevent all damage that would be
// dealt to this creature by enchanted creatures" (Wall of Putrid Flesh): the source
// is a creature with an Aura attached to it, read through the layers as the damage
// would be dealt.
func OldB875PreventDamageFromEnchantedCreatures(label string) game.ReplacementEffect {
	r := oldB875PreventAllDamageToThisFrom(label, func(g *game.Game, _ *game.Card, source uuid.UUID) bool {
		src, ok := g.LookupCardForEffect(source)
		if !ok || !src.IsCreature() || !OnBattlefield(g, source) {
			return false
		}
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.AttachedTo.ID == source && c.HasSubtype("Aura") {
				return true
			}
		}
		return false
	})
	r.Label = label
	return r
}
