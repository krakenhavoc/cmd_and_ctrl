package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nim Mongoose — Creature — Zombie Mongoose {B}, 2/1 (Unknown Event playtest, gap7
// f064, #6479):
//
//	"Shroud (This creature can't be the target of spells or abilities.)
//	 Nim Mongoose enters the battlefield tapped.
//	 Threshold — Nim Mongoose gets +1/+0 for each artifact you control as long as
//	 seven or more cards are in your graveyard."
//
// Shroud is a printed keyword and the tapped entry is the shared enters-tapped
// replacement. Threshold is the ability word (CR 207.2c): a layer-7c self static
// that is active only while its controller's graveyard holds seven cards and counts
// the artifacts they control as the layers are applied, the Mongoose included when
// it is one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b0c6fd5b-30ff-4348-af8f-52dc13d7b4a6",
		Name:            "Nim Mongoose",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"shroud"},
		Replacements:    []game.ReplacementEffect{effects.SelfEntersTapped()},
		Static: []game.StaticAbility{{
			Label:     "Threshold — Nim Mongoose gets +1/+0 for each artifact you control as long as seven or more cards are in your graveyard.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				p := g.PlayerByIDForEffect(source.Controller)
				if p == nil || p.Graveyard == nil || len(p.Graveyard.Cards) < 7 {
					return
				}
				n := 0
				for _, b := range g.BattlefieldCardsForEffect() {
					if b.Controller == source.Controller && effects.HasFold(b.Effective().Types, "Artifact") {
						n++
					}
				}
				c.Power += n
			},
		}},
	})
}
