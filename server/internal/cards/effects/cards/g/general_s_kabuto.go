package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// General's Kabuto — Artifact — Equipment {4} (Champions of Kamigawa, #5603):
//
//	"Equipped creature has shroud.
//	 Prevent all combat damage that would be dealt to equipped creature.
//	 Equip {2}"
//
// Shroud is a grant to the attached creature (Whispersilk Cloak's shape). The
// prevention is Gaseous Form's CR 615.1a replacement read on the damage's
// recipient only: combat damage that would be dealt to whatever the Kabuto is
// attached to, as it would be dealt. Damage the creature deals, and noncombat
// damage to it, are untouched.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cf17889e-9201-4af7-bc2a-9539b04fea15",
		Name:         "General's Kabuto",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.GrantToAttached("shroud")},
		Replacements: []game.ReplacementEffect{{
			Watches:         []game.EventKind{game.EventDealDamage},
			Prevention:      true,                          // CR 615.1a — "prevent"; CR 615.12 reads it
			PreventionNames: game.PreventionNamesRecipient, // CR 801.13b
			PreventsAll:     true,
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return src != nil && ev.Kind == game.RepEventDamage && ev.IsCombatDamage && ev.DamageAmount > 0 && src.IsAttachedTo(ev.DamageTarget)
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.Cancel()
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
			Label:      "General's Kabuto — prevent all combat damage that would be dealt to equipped creature",
		}},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}
