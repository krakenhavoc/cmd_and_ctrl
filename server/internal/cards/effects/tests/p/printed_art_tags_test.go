package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 seam S7-31: ArtShows and ArtLacks answer only for an artwork whose
// Scryfall Tagger tag set is known; an unknown artwork matches neither, so
// a card can never guess what an untagged illustration shows.
func TestArtShowsAndArtLacksReadOnlyKnownArtwork(t *testing.T) {
	tree := game.Card{Name: "Forest", Printed: &game.PrintedFacts{IllustrationID: "53de2234-ad4c-4a93-9a52-cbc02e7f1f99", ArtTagged: true, ArtTags: []string{"tree"}}}
	none := game.Card{Name: "Plains", Printed: &game.PrintedFacts{IllustrationID: "d307444f-0648-40d0-a06d-fcca3b874c66", ArtTagged: true}}
	unknown := game.Card{Name: "Island", Printed: &game.PrintedFacts{IllustrationID: "75065f59-569d-49cd-8963-55849c42088b"}}
	token := game.Card{Name: "Treefolk", TypeLine: "Token Creature — Treefolk"}

	shows, lacks := effects.ArtShows("tree"), effects.ArtLacks("tree")
	for _, tc := range []struct {
		name        string
		c           game.Card
		show, lacks bool
	}{
		{"tree art", tree, true, false},
		{"known art without a tree", none, false, true},
		{"untagged art", unknown, false, false},
		{"a token", token, false, false},
	} {
		if got := shows(nil, uuid.Nil, tc.c); got != tc.show {
			t.Errorf("%s: ArtShows = %v, want %v", tc.name, got, tc.show)
		}
		if got := lacks(nil, uuid.Nil, tc.c); got != tc.lacks {
			t.Errorf("%s: ArtLacks = %v, want %v", tc.name, got, tc.lacks)
		}
	}
}
