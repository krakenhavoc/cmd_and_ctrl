package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hornet Queen — Creature — Insect {4}{G}{G}{G}, 2/2 (EDHREC rank
// 1696):
//
//	"Flying, deathtouch
//	 When this creature enters, create four 1/1 green Insect creature
//	 tokens with flying and deathtouch."
//
// Seven mana for five deathtouch flyers — the green deck's wall
// against any attacker at the table. The tokens carry their two
// keywords on the template (a token has no oracle ID for the
// catalog to key on), which is the same surface the Queen's own
// printed keywords reach through the layer engine.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3b1f8108-6911-49e9-8f78-f950bb58cb6c",
		Name:         "Hornet Queen",
		Completeness: effects.CompletenessFull,
		// #8111: its enters Insects, so the cast and a search price them.
		Purpose:         game.Purpose{Tokens: 4, CreatureTokens: 4, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying,deathtouch"},
		PrintedKeywords: []string{"flying", "deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Hornet Queen — create four 1/1 Insects with flying and deathtouch", effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Insect with flying and deathtouch"), N: 4})),
		},
	})
}
