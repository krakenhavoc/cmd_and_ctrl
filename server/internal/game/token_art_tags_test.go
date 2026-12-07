package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// token_art_tags_test.go — S82 GAP9, owner answer Q25 (b): a token's art is
// its printing's, and a token with no printed art shows nothing.

// withTokenArt wires both hooks for one test: the resolver draws every token
// with `printing` ("" for no art), and the art-tags lookup answers `tags`
// for that printing (unknown when tagged is false).
func withTokenArt(t *testing.T, printing string, tags []string, tagged bool) {
	t.Helper()
	prevResolver, prevTags := TokenArtResolver, PrintingArtTags
	t.Cleanup(func() { TokenArtResolver, PrintingArtTags = prevResolver, prevTags })
	TokenArtResolver = func(TokenArtRequest) string { return printing }
	PrintingArtTags = func(id string) (string, []string, bool) {
		if id != printing {
			return "", nil, false
		}
		return "ill-" + printing, tags, tagged
	}
}

func mintTestToken(t *testing.T, g *Game, owner uuid.UUID) Card {
	t.Helper()
	var tok Card
	g.WithWriteLock(func() {
		made, err := g.CreateTokensForEffect(owner, Card{Name: "Goblin", TypeLine: "Token Creature — Goblin", Power: 1, Toughness: 1}, 1, TokenEntryOptions{})
		if err != nil || len(made) != 1 {
			t.Fatalf("create token: %v %v", made, err)
		}
		c := g.findCardByIDLocked(made[0])
		if c == nil {
			t.Fatal("the token is not on the battlefield")
		}
		tok = *c
	})
	return tok
}

func TestATokenWithNoPrintedArtShowsNothing(t *testing.T) {
	withTokenArt(t, "", nil, false)
	g := newActiveGame(t)
	tok := mintTestToken(t, g, g.Seats[0].ID)
	if !tok.PrintedArtTagged() {
		t.Fatal("a token with no printed art reads as unknown")
	}
	for _, tag := range []string{"hot", "open-mouth", "facing-left", "facing-right"} {
		if shows, known := tok.PrintedArtShows(tag); shows || !known {
			t.Errorf("%s: shows %v known %v, want known and not shown", tag, shows, known)
		}
	}
}

func TestATokenIsJudgedByItsPrintingsArt(t *testing.T) {
	printing := uuid.NewString()
	withTokenArt(t, printing, []string{"facing-right", "hot"}, true)
	g := newActiveGame(t)
	tok := mintTestToken(t, g, g.Seats[0].ID)
	if tok.ScryfallID != printing || !tok.TokenArtOnly {
		t.Fatalf("the token's art printing %q (art only %v), want %q", tok.ScryfallID, tok.TokenArtOnly, printing)
	}
	if shows, known := tok.PrintedArtShows("hot"); !shows || !known {
		t.Errorf("hot: shows %v known %v, want shown", shows, known)
	}
	if shows, known := tok.PrintedArtShows("facing-left"); shows || !known {
		t.Errorf("facing-left: shows %v known %v, want known and not shown", shows, known)
	}
	if p := tok.Facts(); p == nil || p.IllustrationID != "ill-"+printing || !slices.Equal(p.ArtTags, []string{"facing-right", "hot"}) {
		t.Errorf("the token's printed facts %+v", p)
	}
}

func TestATokenWhosePrintingsArtIsUntaggedIsUnknown(t *testing.T) {
	withTokenArt(t, uuid.NewString(), nil, false)
	g := newActiveGame(t)
	tok := mintTestToken(t, g, g.Seats[0].ID)
	if shows, known := tok.PrintedArtShows("hot"); shows || known {
		t.Errorf("hot on an untagged printing: shows %v known %v, want unknown", shows, known)
	}
	// With no index at all, a token drawn with a printing is unknown too.
	PrintingArtTags = nil
	tok = mintTestToken(t, g, g.Seats[0].ID)
	if tok.PrintedArtTagged() {
		t.Error("a token with a printing and no art index reads as known")
	}
}

// A token restored from a snapshot keeps the answer it was minted with.
func TestATokensArtSurvivesTheSnapshot(t *testing.T) {
	withTokenArt(t, "", nil, false)
	g := newActiveGame(t)
	tok := mintTestToken(t, g, g.Seats[0].ID)
	_, back := roundTrip(t, g)
	var c *Card
	back.WithWriteLock(func() { c = back.findCardByIDLocked(tok.InstanceID) })
	if c == nil {
		t.Fatal("the token did not survive the snapshot")
	}
	if shows, known := c.PrintedArtShows("hot"); shows || !known {
		t.Errorf("restored token: shows %v known %v, want known and not shown", shows, known)
	}
}
