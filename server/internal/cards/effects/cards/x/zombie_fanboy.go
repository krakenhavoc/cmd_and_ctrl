package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Zombie Fanboy — Creature — Zombie Gamer {2}{B}, 1/1 (Unhinged):
//
//	"As this creature enters, choose an artist.
//	 Whenever a permanent with art by the chosen artist is put into a
//	 graveyard, put two +1/+1 counters on this creature."
//
// S82 seam S8-35 (#6479, Q17 (a)): the artist is chosen from the card
// database's illustrators. Only a permanent can be "put into a graveyard"
// as a permanent, so this is any permanent going from the battlefield to a
// graveyard, any controller's; a token or a copy has no printing, so art
// by no one. Before an artist is chosen nothing triggers it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3c813e0b-2454-4096-b314-6fc6ffd3eddc",
		Name:         "Zombie Fanboy",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseArtistAsEnters("Zombie Fanboy — choose an artist"),
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.NewZone != game.ZoneGraveyard {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && effects.ArtByChosenArtist(&c, source)
			}, "Zombie Fanboy — put two +1/+1 counters on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 2})),
		},
	})
}
