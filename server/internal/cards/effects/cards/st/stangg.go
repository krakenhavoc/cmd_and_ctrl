package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stangg — Legendary Creature — Human Warrior {4}{R}{G}, 3/4 (Legends, S82 OLD batch 883, #5639):
//
//	"When Stangg enters, create Stangg Twin, a legendary 3/4 red and green Human
//	 Warrior creature token. Exile that token when Stangg leaves the battlefield.
//	 Sacrifice Stangg when that token leaves the battlefield."
//
// Three linked abilities (CR 607.2e), Diabolic Servitude's shape: the enters
// trigger makes the Twin and records it as Stangg's linked permanent, as the
// object it became; the second watches that object leave the battlefield and
// sacrifices Stangg; the third reads the link as Stangg leaves (last-known
// information once it has gone) and exiles the Twin only while it is still that
// object on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "739eac91-3029-4ce7-9885-0af3ddea472e",
		Name:         "Stangg",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Stangg — create Stangg Twin, a legendary 3/4 red and green Human Warrior creature token", effects.OldB883StanggEnters),
			effects.On(game.EventLTB, effects.OldB883StanggTwinLeft,
				"Stangg — Stangg Twin left the battlefield: sacrifice Stangg", effects.OldB883SacrificeStangg),
			effects.On(game.EventLTB, effects.Self,
				"Stangg — it left the battlefield: exile Stangg Twin", effects.OldB883ExileTheLinkedPermanent),
		},
	})
}
