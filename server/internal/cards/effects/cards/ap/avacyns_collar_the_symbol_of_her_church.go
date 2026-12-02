package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Avacyn's Collar, the Symbol of Her Church — Artifact — Equipment {1}{W}
// (Mystery Booster 2, S82 gap batch d131, #5465):
//
//	"Equipped creature can't attack, block, or transform, and its activated
//	 abilities can't be activated.
//	 Shackle {3} ({3}: Attach to target creature you don't control. Shackle only
//	 as a sorcery.)"
//
// The static is Bound by Moonsilver's (CantAttack, CantBlock and the
// can't-transform seam, CR 101.2) with Prison Term's activation lock
// (CantActivate, and CantActivateMana because a mana ability is an activated
// ability, CR 605.1a). Shackle is Bloodthirsty Blade's attach: an ordinary
// sorcery-speed activated ability, not the equip keyword, with its own target
// clause (a creature you don't control: an opponent's).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2aa38529-9ae6-4479-99f6-ffb8065bd6e6",
		Name:         "Avacyn's Collar, the Symbol of Her Church",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Equipped creature can't attack, block, or transform, and its activated abilities can't be activated.",
			Layer:     game.Layer6Ability,
			AppliesTo: effects.AttachedToSource,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Restrictions |= game.CantAttackOrBlock | game.CantActivate | game.CantActivateMana
				c.CantTransform = true
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:        "Shackle {3}",
			Cost:         effects.ManaCost("{3}"),
			Targets:      effects.TargetCreature("target creature you don't control", effects.OpponentControls()),
			SorcerySpeed: true,
			Effect:       effects.AttachSourceToTarget,
		}},
	})
}
