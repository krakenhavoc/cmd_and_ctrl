package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ineffable Blessing (the artist version) — Enchantment {1}{G} (Unstable):
//
//	"As this enchantment enters, choose an artist.
//	 Whenever a creature you control with art by the chosen artist enters,
//	 draw a card."
//
// S82 seam S8-35 (#6479, Q17 (a)): the artist is chosen from the card
// database's illustrators. A creature has art by an artist its printing
// credits; a token or a copy has no printing, so art by no one. Before an
// artist is chosen nothing triggers it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "203ba042-f65b-4052-96b4-f11167693828",
		Name:         "Ineffable Blessing",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseArtistAsEnters("Ineffable Blessing — choose an artist"),
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.IsCreature() && effects.ArtByChosenArtist(&c, source)
			}, "Ineffable Blessing — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
