package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Surgeon General Commander — Legendary Creature — Wombat Bat Chameleon
// {3}{G}, 3/3 (Unknown Event playtest, #6479 f152):
//
//	"Whenever you augment, enchant, or mutate a creature you control, draw
//	 a card.
//	 {T}: Add {W}, {U}, {B}, {R}, or {G}."
//
// One ability, three events: you combine an augment card with a host you
// control (game.EventAugment), an Aura you control becomes attached to a
// creature you control (game.EventAttach, not a re-attach to the same
// creature, which does nothing), or a mutating creature spell you control
// merges with a creature you control (game.EventMutate). The creature is
// read as it is after the event.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cd6f44b7-4e30-4728-b199-3d1479e7b27b",
		Name:         "Surgeon General Commander",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventAugment, game.EventAttach, game.EventMutate}, surgeonGeneralCommanderWhen,
				"Surgeon General Commander — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "Add {W}, {U}, {B}, {R}, or {G}",
		}},
	})
}

// surgeonGeneralCommanderWhen is "you augment, enchant, or mutate a
// creature you control".
func surgeonGeneralCommanderWhen(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Actor != source.Controller {
		return false
	}
	target := ev.CardID
	if ev.Kind == game.EventAttach {
		if ev.Label != "Aura" || ev.AlreadyAttached {
			return false
		}
		target = ev.Target
	}
	c, ok := g.LookupCardForEffect(target)
	return ok && c.IsCreature() && c.Controller == source.Controller && effects.B15OnBattlefield(g, target)
}
