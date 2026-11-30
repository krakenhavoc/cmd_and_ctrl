package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Angry Mob — Creature — Human {2}{W}{W}, 2+*/2+* (The Dark, S82 OLD b862,
// #5638):
//
//	"Trample
//	 During your turn, Angry Mob's power and toughness are each equal to 2 plus
//	 the number of Swamps your opponents control. During turns other than yours,
//	 Angry Mob's power and toughness are each 2."
//
// A layer 7a characteristic-defining ability (CR 604.3, 613.4a) that reads
// whose turn it is and counts the Swamps (by effective subtype, a word of the
// card's text, CR 612.2) the controller's opponents control as the layers are
// recomputed. A Swamp an opponent stole, or one that changed hands, counts for
// whoever controls it now.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "967c2c79-7e49-448d-8d30-b2eb08b21d0a",
		Name:            "Angry Mob",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Static: []game.StaticAbility{{
			Label:     "During your turn, Angry Mob's power and toughness are each equal to 2 plus the number of Swamps your opponents control. During turns other than yours, Angry Mob's power and toughness are each 2.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := 2
				if effects.IsActivePlayer(g, source.Controller) {
					swamp := source.TextSubtype("Swamp")
					n += effects.S82OldB862OpponentsPermanentsCount(g, source.Controller, func(p game.Card) bool { return p.HasSubtype(swamp) })
				}
				c.Power, c.Toughness = n, n
			},
		}},
	})
}
