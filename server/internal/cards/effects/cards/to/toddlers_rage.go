package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Toddler's Rage — Enchantment — Aura {1}{R} (Mystery Booster 2 playtest):
//
//	"Flash
//	 Enchant creature
//	 Enchanted creature gets +2/+1 and has tantrum. (It's like trample but for
//	 blocking.)"
//
// Frantic Strength's statics with +2/+1 and tantrum: game.KeywordTantrum is
// CR 702.19's trample for a blocking creature (game/tantrum.go), so the
// enchanted creature, blocking, assigns lethal damage to what it blocks and
// the rest to the attacking player.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d8c850fb-dfc9-4e56-b942-5d3803629d0d",
		Name:            "Toddler's Rage",
		Purpose:         game.Purpose{Aura: game.AuraBenefit, Answers: game.AnswerPump},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Targets:         effects.EnchantCreature(),
		Static: []game.StaticAbility{
			effects.PumpAttached(2, 1),
			effects.GrantToAttached(game.KeywordTantrum),
		},
	})
}
