package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Instill Energy — Enchantment — Aura {G} (Limited Edition Alpha, S82 OLD batch 896, #5642):
//
//	"Enchant creature
//	 Enchanted creature can attack as though it had haste.
//	 {0}: Untap enchanted creature. Activate only during your turn and only once each turn."
//
// The haste waiver covers attacking only (CR 302.6): the creature's {T} abilities stay sick. The
// untap is the Aura's own ability, usable by the Aura's controller on their own turn once each turn
// (Nature's Chosen's untap).
//
// No simplification.
func init() {
	const label = "{0}: Untap enchanted creature. Activate only during your turn and only once each turn."
	effects.Register(effects.Spec{
		OracleID:     "8695c3c1-fb4b-4429-ae33-ec186f68796b",
		Name:         "Instill Energy",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.S82OldB896EnchantedCanAttackAsThoughHaste()},
		Activated: []effects.ActivatedAbility{{
			Label:     label,
			Purpose:   game.Purpose{Answers: game.AnswerSurvive},
			Cost:      effects.ManaCost("{0}"),
			Condition: effects.AllConditions(effects.DuringYourTurn(), effects.OncePerTurnActivation(label)),
			Effect:    effects.OldB816UntapEnchantedCreature,
		}},
	})
}
