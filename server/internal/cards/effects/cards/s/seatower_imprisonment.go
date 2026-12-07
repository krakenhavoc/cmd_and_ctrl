package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Seatower Imprisonment — Enchantment — Aura {2}{W}{W} (Alchemy Horizons:
// Baldur's Gate, S82 GAP8 g001, #6479):
//
//	"Enchant creature or planeswalker you don't control
//	 When this enchantment enters, conjure a card named Soldiers of the Watch
//	 onto the battlefield.
//	 Enchanted permanent can't attack or block, and its activated abilities
//	 can't be activated."
//
// Arrest's lock (CR 602.5, loyalty abilities included, CR 606.1) on a
// creature or planeswalker you don't control, and a conjure onto the
// battlefield: the controller owns the card and it enters through the
// ordinary entry. Soldiers of the Watch is a catalog card with a conjurable
// record.
func init() {
	conjure := effects.CheckConjure("Seatower Imprisonment", effects.Conjure{
		Names: []string{"Soldiers of the Watch"}, Zone: game.ZoneBattlefield,
	})
	effects.Register(effects.Spec{
		OracleID:     "7fb675e7-1fca-4b51-9629-ac2ed4dca217",
		Name:         "Seatower Imprisonment",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("enchant creature or planeswalker you don't control", effects.And(effects.Or(effects.Creature(), effects.Planeswalker()), effects.OpponentControls())),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static: []game.StaticAbility{
			effects.RestrictAttached(game.CantAttackOrBlock | game.CantActivate | game.CantActivateMana),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Seatower Imprisonment — conjure a card named Soldiers of the Watch onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					return conjure.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
