package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_22_helpers.go — S82 seam S8-22 (#6479, GAP8 plan): the art
// questions the catalog cards built on the filled art_tags.json ask.

// ArtShowsAny matches a card whose printed artwork is known to show at least
// one of tags (Scryfall Tagger slugs). It is ArtShows over several slugs: an
// unknown artwork, a token, a copy and a face-down card match none.
func ArtShowsAny(tags ...string) CardPredicate {
	want := append([]string(nil), tags...)
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		for _, t := range want {
			if shows, known := c.PrintedArtShows(t); known && shows {
				return true
			}
		}
		return false
	}
}

// YouCastASpellWithTheChosenArt is "whenever you cast a spell with the chosen
// object in its art" (Ignacio of Myra's Marvels): the source's CR 614.12
// chosen option (ChooseOptionAsEnters) is a Tagger slug, and the spell's
// printed artwork must be known to show it. Before the choice is made, or on
// an unknown artwork, it does not trigger.
func YouCastASpellWithTheChosenArt(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor != source.Controller {
		return false
	}
	tag := g.ChosenOptionOf(source.InstanceID)
	if tag == "" {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok {
		return false
	}
	shows, known := c.PrintedArtShows(tag)
	return known && shows
}
