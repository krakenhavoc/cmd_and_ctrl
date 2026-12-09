package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Verdant Dread — Enchantment {1}{G} (Year of Duskmourn, Arena Alchemy; #6479):
//
//	"Whenever Verdant Dread or another permanent you control named Verdant Dread
//	 enters, manifest dread.
//	 {3}{G}{G}: Conjure a card named Verdant Dread onto the battlefield. Activate
//	 only as a sorcery."
//
// The trigger reads the entering permanent's name (a conjured copy is "another
// permanent you control named Verdant Dread"), so the first enters it and every
// conjured copy manifests dread (CR 701.62a). The ability is sorcery-speed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6fb3d9a8-40f7-439b-82ae-c74e146979ae",
		Name:         "Verdant Dread",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && game.PermanentHasName(c, "Verdant Dread")
			}, "Verdant Dread — manifest dread", effects.Do(effects.ManifestDread{})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{3}{G}{G}: Conjure a card named Verdant Dread onto the battlefield. Activate only as a sorcery.",
			Cost:         effects.ManaCost("{3}{G}{G}"),
			SorcerySpeed: true,
			Effect:       effects.Do(effects.CheckConjure("Verdant Dread", effects.Conjure{Names: []string{"Verdant Dread"}, Zone: game.ZoneBattlefield})),
		}},
	})
}
