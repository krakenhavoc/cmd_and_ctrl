package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lys Alana Bowmaster — Creature — Elf Archer {2}{G} 2/2 (Commander Legends, S82 older-set gap c006, #5507):
//
//	"Reach
//	 Whenever you cast an Elf spell, you may have this creature deal 2 damage to
//	 target creature with flying."
//
// Lys Alana Huntmaster's cast condition (the spell is read off the stack, so a
// changeling counts), with an optional two damage to a target creature with
// flying as the payoff (Exuberant Firestoker's optional targeted trigger). The
// target is chosen as the trigger is put on the stack, and "you may" is asked as
// it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "135e6545-4ec5-4136-9019-3fda92052b7a",
		Name:            "Lys Alana Bowmaster",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Optional(effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B17ElfSpellCastByYou(ev, source, g)
			}, "Lys Alana Bowmaster — it deals 2 damage to target creature with flying", effects.SourceDealsDamageToEachLegalTarget(2)),
				"Lys Alana Bowmaster — deal 2 damage to the target?"),
				effects.TargetCreature("target creature with flying", effects.HasKeyword("flying"))),
		},
	})
}
