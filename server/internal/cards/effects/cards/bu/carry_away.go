package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Carry Away — Enchantment — Aura {U}{U} (Darksteel, S82 OLD, #5605):
//
//	"Enchant Equipment
//	 When this Aura enters, unattach enchanted Equipment.
//	 You control enchanted Equipment."
//
// Artificer's Hex's "Enchant Equipment" (the enchant-permanent spec narrowed to
// the Equipment subtype) and Binding Grasp's layer 2 control change. The entering
// trigger unattaches the Equipment from whatever it equips, the Aura's own host
// as it is as the trigger resolves; one that is not attached is left alone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "913b57de-f921-40ea-9124-0da35a269181",
		Name:         "Carry Away",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(effects.HasSubtype("Equipment")),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static:       []game.StaticAbility{effects.ControlAttachedBySource()},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Carry Away — unattach enchanted Equipment", func(g *game.Game, item *game.StackItem) error {
				aura, ok := g.LookupCardForEffect(item.SourceCardID)
				if !ok || aura.AttachedTo.Kind != game.TargetCard {
					return nil
				}
				return g.UnattachForEffect(aura.AttachedTo.ID)
			}),
		},
	})
}
