package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Artifact Possession — Enchantment — Aura {2}{B} (Antiquities, S82 OLD b887, #5640):
//
//	"Enchant artifact
//	 Whenever enchanted artifact becomes tapped or a player activates an ability of enchanted artifact
//	 without {T} in its activation cost, this Aura deals 2 damage to that artifact's controller."
//
// One trigger over three events: the enchanted artifact tapping, and any activation of one of its
// abilities (mana abilities included, CR 605.3) whose cost has no {T} (Event.TapSymbol). An ability with
// {T} hurts once, by the tap. The damaged player is the artifact's controller as it last existed
// (CR 608.2h), fixed as the trigger is put on the stack.
//
// An activation whose cost took the artifact off the battlefield doesn't trigger it, though a tap in
// that cost does. Artifact Possession has no ruling on that; it follows Illusionist's Bracers' by
// analogy, by owner decision (#7883).
//
// No simplification.
func init() {
	const label = "Artifact Possession — 2 damage to that artifact's controller"
	t := effects.OnAny([]game.EventKind{game.EventTapCard, game.EventActivateAbility, game.EventManaAbilityActivated},
		effects.OldB887ArtifactPossessionWhen, label, effects.OldB887ArtifactPossessionDamage)
	t.Build = effects.OldB885HauntingWindBuild(label)
	effects.Register(effects.Spec{
		OracleID:     "5c641df8-97d7-484b-8d0e-790279fd6177",
		Name:         "Artifact Possession",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(effects.Artifact()),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered:    []game.TriggeredAbility{t},
	})
}
