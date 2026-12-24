package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Uncivil Unrest — Enchantment {4}{R} (EDHREC rank 2954):
//
//	"Nontoken creatures you control have riot. (They enter with your
//	 choice of a +1/+1 counter or haste.)
//	 If a creature you control with a +1/+1 counter on it would deal
//	 damage to a permanent or player, it deals double that damage
//	 instead."
//
// The Gruul damage doubler.
//
//   - Riot is a layer-6 keyword grant, Rhythm of the Wild's (ADR 0109
//     §10): a nontoken creature entering under it has riot as it would
//     exist on the battlefield, so the CR 614.12 look-ahead finds it and
//     its controller chooses the counter or haste as it enters. The
//     counter rides the entry event, so it is on the creature before
//     its enters trigger fires and a Hardened Scales applies on top.
//   - The doubling is a damage replacement gated on the SOURCE: a
//     creature the controller controls that has a +1/+1 counter at
//     the moment the damage would be dealt, combat and noncombat
//     alike, to any permanent or player
//     (b28DoubleDamageFromCounteredCreaturesYouControl). CR 616:
//     with a second doubler the affected player orders them.
//   - The Purpose declares the doubling (#7729): a DamageBonus of
//     times 2 whose sources are its controller's creatures with a
//     +1/+1 counter, so the bot reads a countered attacker's damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bd655e8b-f192-4635-9e23-357b6f89ef8f",
		Name:         "Uncivil Unrest",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{DamageBonus: &game.DamageBonus{Times: 2, PlusOneCounterSources: true}},
		Static:       []game.StaticAbility{effects.NontokenCreaturesYouControlHave(game.KeywordRiot)},
		Replacements: []game.ReplacementEffect{
			effects.B28DoubleDamageFromCounteredCreaturesYouControl("Uncivil Unrest: double damage from a creature with a +1/+1 counter"),
		},
	})
}
