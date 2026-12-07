package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Drawn Together — Enchantment {2}{W}{W} (Unhinged):
//
//	"As this enchantment enters, choose an artist.
//	 Creatures with art by the chosen artist get +2/+2."
//
// S82 seam S8-35 (#6479, owner answer Q17 (a)): the artist is chosen from
// the card database's illustrators. "Creatures" is every creature, any
// controller's; a creature has art by an artist its printing credits (a
// token or a copy has no printing, so art by no one). Before an artist is
// chosen nothing gets the bonus.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "712590a9-71ac-4a82-b9de-b256bf42a3be",
		Name:         "Drawn Together",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseArtistAsEnters("Drawn Together — choose an artist"),
		Static:       []game.StaticAbility{effects.ArtByChosenArtistAnthem(2, 2)},
	})
}
