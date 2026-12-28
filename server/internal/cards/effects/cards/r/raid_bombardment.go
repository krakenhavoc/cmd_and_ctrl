package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Raid Bombardment — Enchantment {2}{R} (EDHREC rank 3476):
//
//	"Whenever a creature you control with power 2 or less attacks,
//	 this enchantment deals 1 damage to the player or planeswalker
//	 that creature is attacking."
//
// The go-wide deck's reach. One trigger per small attacker — the
// engine emits one EventAttack per declared creature, exactly the
// printed once-per-creature shape — with the power read as the
// creature is declared (counters and anthems included), and the
// damage from the enchantment to the player or planeswalker the
// creature was declared against, read off the attack event (Cavalcade
// of Calamity's body). A creature attacking a battle deals none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1734e777-d34a-4526-ae24-ef034f147cc5",
		Name:         "Raid Bombardment",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AboutEventTarget(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B33SmallCreatureYouControlAttacked(ev, source, g)
			}, "Raid Bombardment — deal 1 damage to the player that creature is attacking",
				effects.OldB175HitTheAttackedPlayerOrPlaneswalker(1))),
		},
	})
}
