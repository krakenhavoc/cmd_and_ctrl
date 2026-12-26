package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Haunting Wind — Enchantment {3}{B} (Antiquities, S82 OLD b885, #5640):
//
//	"Whenever an artifact becomes tapped or a player activates an artifact's ability without {T}
//	 in its activation cost, this enchantment deals 1 damage to that artifact's controller."
//
// One printed trigger over three events: any tap of an artifact (a cost, an effect or an attack), and
// any activation, mana abilities included (CR 605.3), of an artifact's ability whose cost has no {T}
// (Event.TapSymbol). The damaged player is the artifact's controller as it last existed on the
// battlefield (CR 608.2h), fixed as the trigger is put on the stack; a player who has left takes none.
//
// No simplification.
func init() {
	const label = "Haunting Wind — 1 damage to that artifact's controller"
	t := effects.OnAny([]game.EventKind{game.EventTapCard, game.EventActivateAbility, game.EventManaAbilityActivated},
		effects.OldB885HauntingWindWhen, label, effects.OldB885HauntingWindDamage)
	t.Build = effects.OldB885HauntingWindBuild(label)
	// tap55 (#8386): an artifact tapped for mana costs its controller 1 life.
	t.TapToll = game.TapToll{Damage: 1, Of: game.TapTollArtifact}
	effects.Register(effects.Spec{
		OracleID:     "cbd2d38b-6402-44b7-ba27-d854268e31d0",
		Name:         "Haunting Wind",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}
