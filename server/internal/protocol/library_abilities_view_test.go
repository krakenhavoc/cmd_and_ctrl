package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// library_abilities_view_test.go — S82 GAP12 (#6479): a library card's own
// activated rows reach its owner's frame on `library_abilities`, and no one
// else's.

func pushLibraryAbilityCard(lib *game.Zone, owner uuid.UUID, searching bool) uuid.UUID {
	id := uuid.New()
	lib.PushBottom(game.Card{
		InstanceID: id,
		Name:       "_____",
		TypeLine:   "Creature — Shapeshifter",
		OracleID:   "00000000-0000-0000-0000-00000000cafe",
		Owner:      owner,
		Controller: owner,
		ActivatedAbilities: []game.ActivatedAbilityShape{{
			Label:                 "{1}: rename",
			Cost:                  game.AbilityCost{Mana: "{1}"},
			Zones:                 []game.ZoneKind{game.ZoneLibrary, game.ZoneHand},
			AnyTime:               !searching,
			WhileSearchingLibrary: searching,
		}},
	})
	return id
}

func TestLibraryAbilitiesReachTheOwnerAlone(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := pushLibraryAbilityCard(me.Library, me.ID, false)

	v := FilterViewFor(ViewOfGame(g), me.ID.String())
	got := v.Seats[0].LibraryAbilities
	if len(got) != 1 || got[0].InstanceID != id.String() || got[0].Name != "_____" || !got[0].KnownByYou {
		t.Fatalf("library_abilities = %+v, want the one card, named", got)
	}
	if rows := got[0].ZoneAbilities; len(rows) != 1 || !rows[0].AnyTime || rows[0].ManaCost != "{1}" {
		t.Fatalf("zone_abilities = %+v, want the one any_time row", rows)
	}
	// The library itself is no more visible than it was.
	for _, c := range v.Seats[0].Library.Cards {
		if c.InstanceID == id.String() && c.KnownByYou {
			t.Errorf("the library zone shows the card's identity")
		}
	}

	theirs := FilterViewFor(ViewOfGame(g), opp.ID.String())
	if n := len(theirs.Seats[0].LibraryAbilities); n != 0 {
		t.Errorf("an opponent sees %d of my library cards", n)
	}
	if n := len(FilterViewFor(ViewOfGame(g), SpectatorViewerID).Seats[0].LibraryAbilities); n != 0 {
		t.Errorf("a spectator sees %d of my library cards", n)
	}
}

// A "while searching your library" row is the search prompt's, not this
// list's.
func TestLibraryAbilitiesLeaveOutSearchRows(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	pushLibraryAbilityCard(me.Library, me.ID, true)
	v := FilterViewFor(ViewOfGame(g), me.ID.String())
	if n := len(v.Seats[0].LibraryAbilities); n != 0 {
		t.Errorf("library_abilities lists %d search-only cards", n)
	}
}
