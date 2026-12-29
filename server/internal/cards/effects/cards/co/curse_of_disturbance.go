package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Curse of Disturbance — Enchantment — Aura Curse {2}{B} (Commander 2017,
// #5533):
//
//	"Enchant player
//	 Whenever enchanted player is attacked, create a 2/2 black Zombie
//	 creature token. Each opponent attacking that player does the same."
//
// Curse of Opulence's shape with a Zombie in place of a Gold token
// (c17CurseWhenAttacked): one declaration is one "is attacked", and each
// attacking opponent creates one Zombie under their own control however
// many creatures they send.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6cbd36d9-de47-41b0-9ef4-a72ca01adccd",
		Name:         "Curse of Disturbance",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPlayer(),
		Triggered: effects.CurseYouAndEachAttackingOpponentDo("Curse of Disturbance — create a 2/2 black Zombie; the attacking opponent does the same",
			"Curse of Disturbance — create a 2/2 black Zombie",
			"Curse of Disturbance — the attacking opponent creates a 2/2 black Zombie",
			func(ctx *effects.Context, player uuid.UUID) error {
				return effects.CreateToken{Template: effects.TokenCard("2/2 black Zombie"), N: 1, Controller: player}.Apply(ctx)
			},
			effects.CreateToken{Template: effects.TokenCard("2/2 black Zombie"), N: 1},
			effects.TheAttackingOpponentCreates{Template: effects.TokenCard("2/2 black Zombie"), N: 1}),
	})
}
