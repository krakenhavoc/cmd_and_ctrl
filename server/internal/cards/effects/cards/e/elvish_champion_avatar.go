package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elvish Champion Avatar — Vanguard, hand +0, life −5 (MTGO Vanguard):
//
//	"You begin the game with a 1/1 green Elf creature token on the
//	 battlefield. It has "{T}: Add {G}.""
//
// The token is one the card's own text describes in full (S82 seams S8-36
// and S9-01, Q18 (a)): a 1/1 green Elf creature with the mana ability
// "{T}: Add {G}." under its token key (the printed Elf tokens are Elf
// Druids or have no ability, so none matches). "You begin the game with" is
// a vanguard's start-of-game rule as data (game.ConspiracyPregame.
// BeginWithTokens): the token is created under the vanguard's owner's
// control once the hands are kept, before the first turn, with no stack.
// The hand and life modifiers are the vanguard's printed numbers (ADR
// 0232).
//
// No simplification.
func init() {
	const oracle = "1560bee0-7e44-47c2-85f3-4b5457cfc668"
	elf := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug: "elvish-champion-avatar-elf",
		Card: game.Card{Name: "Elf", TypeLine: "Token Creature — Elf", Power: 1, Toughness: 1, Colors: []string{"G"}},
		Text: "{T}: Add {G}.",
		Mana: effects.ManaShapes([]effects.ManaAbility{{
			Label:    "{T}: Add {G}.",
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{G}",
		}}),
	})
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Elvish Champion Avatar",
		Completeness: effects.CompletenessFull,
		Pregame:      &game.ConspiracyPregame{BeginWithTokens: []game.Card{elf}},
	})
}
