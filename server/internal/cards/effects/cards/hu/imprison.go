package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Imprison — Enchantment — Aura {B} (Legends, S82 OLD batch 869):
//
//	"Enchant creature
//	 Whenever a player activates an ability of enchanted creature with {T} in
//	 its activation cost that isn't a mana ability, you may pay {1}. If you do,
//	 counter that ability. If you don't, destroy this Aura.
//	 Whenever enchanted creature attacks or blocks, you may pay {1}. If you do,
//	 tap the creature, remove it from combat, and creatures it was blocking that
//	 had become blocked by only that creature this combat become unblocked. If
//	 you don't, destroy this Aura."
//
// The first trigger reads the announcement (EventActivateAbility, whose TapCost
// bit is the {T} symbol in the cost; mana abilities never use it). The second is
// Balduvian Warlord's removal (RemoveBlockerUnblockingForEffect). Declining, or
// being unable to pay, destroys the Aura.
//
// An ability whose cost took the creature off the battlefield doesn't trigger it.
// Imprison has no ruling on that; it follows Illusionist's Bracers' by analogy, by
// owner decision (#7883).
//
// No simplification.
func init() {
	const name = "Imprison"
	effects.Register(effects.Spec{
		OracleID:     "632de66b-2314-4299-847c-16a84bf9121f",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventActivateAbility, effects.OldB869ImprisonActivation,
				name+" — pay {1} to counter that ability, or destroy this Aura",
				effects.OldB869ImprisonOffer(effects.OldB869ImprisonCounterOrDestroy, name+" — pay {1} to counter that ability?")),
			effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, effects.OldB869ImprisonAttacksOrBlocks,
				name+" — pay {1} to tap it and remove it from combat, or destroy this Aura",
				effects.OldB869ImprisonOffer(effects.OldB869ImprisonRemoveOrDestroy, name+" — pay {1} to tap the creature and remove it from combat?")),
		},
	})
}
