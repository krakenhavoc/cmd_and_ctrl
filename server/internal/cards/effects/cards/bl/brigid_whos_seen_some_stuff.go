package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Brigid, Who's Seen Some Stuff — Legendary Creature — Kithkin Archer
// {2}{W}{W}, 3/3 (Mystery Booster 2 playtest, #5465):
//
//	"Vigilance
//	 Nimble (This creature can't be blocked by creatures with power 3 or
//	 greater.)
//	 Kithkin you control have thoughtweft. (A creature with thoughtweft has
//	 all printed keyword abilities of other creatures you control with
//	 thoughtweft.)"
//
// Nimble is the engine's evasion keyword (game/nimble.go). Thoughtweft is a
// keyword token this static grants to every Kithkin creature its controller
// controls, Brigid included; what it does is the engine's layer-6 step
// (game/thoughtweft.go), which lends each creature with thoughtweft the
// printed keyword abilities of the others its controller controls: their
// printed keyword tokens and their catalog rows marked as keyword abilities
// (game/keyword_abilities.go), never a keyword granted to them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f4bf3077-b06b-4cb8-8ff4-3adf4f9da8e9",
		Name:            "Brigid, Who's Seen Some Stuff",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance", game.KeywordNimble},
		Static: []game.StaticAbility{
			effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Kithkin"}, YoursOnly: true}, game.KeywordThoughtweft),
		},
	})
}
