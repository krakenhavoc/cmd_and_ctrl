package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9263: the one card an opponent's library zone may carry, its CR 401.5
// visible top, is marked library_top, so the bot seat can read it as that
// seat's next draw and tell it from any other library card. The viewer's
// own library is never marked, and a library whose top is not revealed
// carries no card to mark.
func TestAnOpponentsRevealedTopIsMarkedLibraryTop(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	const revealer = "test-view-library-top-revealer"
	prev := game.CatalogLibraryTopVisible
	game.CatalogLibraryTopVisible = func(id string) game.LibraryTopVisibility {
		if id == revealer {
			return game.LibraryTopRevealed
		}
		return game.LibraryTopHidden
	}
	t.Cleanup(func() { game.CatalogLibraryTopVisible = prev })
	for _, p := range []*game.Player{me, them} {
		source := game.NewCard("Test Revealer", p.ID)
		source.TypeLine = "Creature — Centaur"
		source.OracleID = revealer
		source.Controller = p.ID
		g.Battlefield.PushTop(source)
	}
	mine := libraryTopCard(me, "My Top", "")
	theirs := libraryTopCard(them, "Their Top", "")

	v := ViewOfGameFor(g, me.ID.String())
	other := cardInZone(v.Seats[1].Library, theirs)
	if other == nil || !other.LibraryTop || other.Name != "Their Top" {
		t.Fatalf("an opponent's revealed top is not marked library_top: %+v", other)
	}
	if len(v.Seats[1].Library.Cards) != 1 {
		t.Errorf("an opponent's library carries %d cards, want its top alone", len(v.Seats[1].Library.Cards))
	}
	for i := range v.Seats[0].Library.Cards {
		if c := &v.Seats[0].Library.Cards[i]; c.LibraryTop {
			t.Errorf("the viewer's own library card %s is marked library_top", c.InstanceID)
		}
	}
	if own := cardInZone(v.Seats[0].Library, mine); own == nil {
		t.Errorf("the viewer's own revealed top is missing from its library")
	}

	// Take the opponent's revealer away: its top is hidden again, so the
	// zone carries no card and nothing is marked.
	for i := len(g.Battlefield.Cards) - 1; i >= 0; i-- {
		if c := g.Battlefield.Cards[i]; c.OracleID == revealer && c.Controller == them.ID {
			g.Battlefield.Cards = append(g.Battlefield.Cards[:i], g.Battlefield.Cards[i+1:]...)
		}
	}
	v = ViewOfGameFor(g, me.ID.String())
	if n := len(v.Seats[1].Library.Cards); n != 0 {
		t.Errorf("a hidden library top still reaches the opponent's view: %d cards", n)
	}
}

// #9263 question (2): an opponent's face-up exiled card that opponent may
// cast already reaches every viewer with its grant, `exile_play.player`
// naming the holder and `until` its window, while `castable_here` stays
// the viewer's own. So "may its owner cast it" needs no new wire field.
func TestAnOpponentsAdventureGrantIsPublic(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	c := game.NewCard("Adventure Knight", them.ID)
	c.OracleID = "view-adventure-oracle-9263"
	c.Layout = game.LayoutAdventure
	c.Faces = []game.Face{
		{Name: "Adventure Knight", TypeLine: "Creature — Knight", ManaCost: "{B}", Power: 1, Toughness: 1},
		{Name: "Adventure Insight", TypeLine: "Instant — Adventure", ManaCost: "{2}{B}"},
	}
	c.SetFace(0)
	c.KnownBy = map[uuid.UUID]bool{me.ID: true, them.ID: true}
	g.Exile.PushTop(c)
	g.GrantCastPermissionOverCardForEffect(c.InstanceID, game.CastPermission{
		Player:   them.ID,
		Duration: game.WhileInZoneDuration(),
		CastOnly: true,
		Faces:    []int{0},
		Label:    "Adventure — cast Adventure Knight from exile",
	})
	v := ViewOfGameFor(g, me.ID.String())
	got := cardInZone(v.Exile, c.InstanceID)
	if got == nil || got.ExilePlay == nil || got.ExilePlay.Player != them.ID.String() {
		t.Fatalf("an opponent's adventure grant does not reach this viewer: %+v", got)
	}
	if got.CastableHere {
		t.Errorf("castable_here is set on another seat's grant")
	}
}
