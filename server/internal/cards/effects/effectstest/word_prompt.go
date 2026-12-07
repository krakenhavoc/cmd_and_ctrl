package effectstest

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// word_prompt.go — test helpers for the S8-35 choose_word cards (#6479).

// FakeArtists is a card database's artist list for a test.
type FakeArtists []string

// CanonicalArtist implements game.ArtistSource.
func (f FakeArtists) CanonicalArtist(name string) (string, bool) {
	for _, a := range f {
		if strings.EqualFold(a, strings.TrimSpace(name)) {
			return a, true
		}
	}
	return "", false
}

// SearchArtists implements game.ArtistSource.
func (f FakeArtists) SearchArtists(q string, limit int) []string {
	var out []string
	for _, a := range f {
		if strings.Contains(strings.ToLower(a), strings.ToLower(q)) && len(out) < limit {
			out = append(out, a)
		}
	}
	return out
}

// InstallArtists installs a card database crediting `names` for the test.
func InstallArtists(t *testing.T, names ...string) {
	t.Helper()
	prev := game.Artists
	game.Artists = FakeArtists(names)
	t.Cleanup(func() { game.Artists = prev })
}

// InstallRulesTexts installs a card database whose Oracle text for each
// oracle ID is texts[id] for the test.
func InstallRulesTexts(t *testing.T, texts map[string]string) {
	t.Helper()
	prev := game.OracleRulesText
	game.OracleRulesText = func(id string) (string, bool) {
		s, ok := texts[id]
		return s, ok
	}
	t.Cleanup(func() { game.OracleRulesText = prev })
}

// AnswerWord answers the open choose_word prompt as `chooser`.
func AnswerWord(t *testing.T, g *game.Game, chooser uuid.UUID, word string) {
	t.Helper()
	c := PendingOfKind(g, game.PendingChoiceWord)
	if c == nil {
		t.Fatalf("no choose_word prompt is open (answering %q)", word)
	}
	if c.Chooser != chooser {
		t.Fatalf("the open choose_word prompt belongs to %s, not %s", c.Chooser, chooser)
	}
	if err := g.ResolveWordChoice(c.ID, chooser, word); err != nil {
		t.Fatalf("ResolveWordChoice(%q): %v", word, err)
	}
}

// PushArtCreature puts a vanilla creature with art by `artist` onto the
// battlefield under `owner` and returns its ID.
func PushArtCreature(g *game.Game, owner uuid.UUID, name, artist string, power, toughness int) uuid.UUID {
	id := uuid.New()
	PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: id, Name: name, TypeLine: "Creature — Bear", Power: power, Toughness: toughness,
		Owner: owner, Controller: owner, Printed: &game.PrintedFacts{Artist: artist},
	})
	return id
}

// PushArtPermanent puts a permanent of `typeLine` with art by `artist`
// onto the battlefield under `owner`, tapped or not, and returns its ID.
func PushArtPermanent(g *game.Game, owner uuid.UUID, name, typeLine, artist string, tapped bool) uuid.UUID {
	id := uuid.New()
	PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: id, Name: name, TypeLine: typeLine, Power: 1, Toughness: 1,
		Owner: owner, Controller: owner, Printed: &game.PrintedFacts{Artist: artist},
	})
	if tapped {
		g.WithWriteLock(func() {
			if c := FindBattlefieldCardForTest(g, id); c != nil {
				c.Tapped = true
			}
		})
	}
	return id
}

// PushArtHandCard puts a card of `typeLine` with art by `artist` into p's
// hand and returns its ID.
func PushArtHandCard(g *game.Game, p *game.Player, name, typeLine, artist string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: typeLine,
			Owner: p.ID, Controller: p.ID, Printed: &game.PrintedFacts{Artist: artist},
		})
	})
	return id
}

