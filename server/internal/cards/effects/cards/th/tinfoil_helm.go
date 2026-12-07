package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tinfoil Helm — Artifact — Equipment {2} (Unknown Event playtest, S82
// gap8 g024, seam S8-12, #6479):
//
//	"Equipped creature has +2/+2 and has protection from Aliens, Birds,
//	 Eldrazi, Lizards, Mutants, Robots, Yetis, and hybrid mana.
//	 Whenever equipped creature deals damage to a player with a conspiracy
//	 in their command zone, draw a card.
//	 Equip {2}"
//
// The seven creature types are Baneslayer Angel's subtype quality (CR
// 702.16, a changeling being each of them); "hybrid mana" is S8-12's
// game.ProtectionQualityHybridMana: a source whose mana cost has a hybrid
// symbol (CR 107.4e, the hybrid Phyrexian ones of CR 107.4f included).
//
// The trigger is any damage, combat or not, to any player who has a
// conspiracy card in their command zone (CR 315.2-315.3, ADR 0227: the
// conspiracies a player put there at the start of the game). A hidden
// agenda is a conspiracy card put there face down (CR 315.2), so a
// face-down one counts too. "Draw a card" is the equipment's controller's,
// and not optional.
//
// No simplification.
func init() {
	const label = "Tinfoil Helm — draw a card"
	effects.Register(effects.Spec{
		OracleID:     "c0c1a8f0-dca3-492a-9ad1-5a1da6d47efe",
		Name:         "Tinfoil Helm",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.PumpAttached(2, 2),
			effects.GrantToAttached("protection from Aliens", "protection from Birds", "protection from Eldrazi",
				"protection from Lizards", "protection from Mutants", "protection from Robots",
				"protection from Yetis", "protection from hybrid mana"),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Amount <= 0 || !source.IsAttachedTo(ev.Source) {
					return false
				}
				return effects.PlayerHasAConspiracyInCommand(g, ev.Target)
			}, label, effects.Do(effects.DrawCards{N: 1})),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{2}")},
	})
}
