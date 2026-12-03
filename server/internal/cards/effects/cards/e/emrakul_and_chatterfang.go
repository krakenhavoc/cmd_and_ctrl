package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Emrakul and Chatterfang — Legendary Creature — Eldrazi Squirrel
// {8}{G}{G}{G}, 15/15 (Unknown Event, S82 gap7 f056, #6479):
//
//	"Devoid (This card has no color.)
//	 Flying, Trample, Forestwalk, protection from non-Squirrels
//	 When you cast Emrakul and Chatterfang, create 15 1/1 green Eldrazi
//	 Squirrel Scion creature tokens with "Sacrifice this creature: Add {G}
//	 or {B}"."
//
// Devoid is the colour-defining keyword (CR 702.114a). "Protection from
// non-Squirrels" is the engine's protection quality for every source that
// is not a Squirrel (game.ProtectionQualityNonSubtype), spells and abilities
// of Squirrels excepted. The cast trigger resolves above the spell, so the
// tokens come even if Emrakul and Chatterfang is countered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3c51bc3d-9f98-4d91-bb7b-a44d48ea06f9",
		Name:            "Emrakul and Chatterfang",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDevoid, "flying", "trample", "forestwalk", "protection from non-squirrels"},
		Purpose:         game.Purpose{Tokens: 15, CreatureTokens: 15},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouCastThisSpell("Emrakul and Chatterfang — create 15 Eldrazi Squirrel Scion tokens",
				effects.Do(effects.CreateToken{Template: effects.EmrakulChatterfangScionToken(), N: 15})),
		},
	})
}
