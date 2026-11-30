package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Powerleech — Enchantment {G}{G} (Antiquities, S82 OLD b886, #5640):
//
//	"Whenever an artifact an opponent controls becomes tapped or an opponent activates an artifact's
//	 ability without {T} in its activation cost, you gain 1 life."
//
// One printed trigger over three events: any tap of an artifact an opponent controls, and any
// activation by an opponent, mana abilities included (CR 605.3), of an artifact's ability whose cost
// has no {T} (Event.TapSymbol). An ability with {T} gains once, by the tap.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "877d42be-f74d-4521-87b7-bb59824d0acc",
		Name:         "Powerleech",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventTapCard, game.EventActivateAbility, game.EventManaAbilityActivated},
				effects.OldB886PowerleechWhen, "Powerleech — you gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
		},
	})
}
