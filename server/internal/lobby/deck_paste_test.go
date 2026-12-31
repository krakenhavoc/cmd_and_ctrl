package lobby

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deckcoverage"
)

// deck_paste_test.go: what a player is told about the deck they pasted
// (#9203 to #9211).

// withCards adds cards to a deck stack's index.
func withCards(cs ...cards.Card) func(*Config) {
	return func(c *Config) {
		for _, card := range cs {
			card.ID, card.OracleID = uuid.New(), uuid.New()
			card.Legalities = map[string]string{"commander": "legal"}
			c.Cards.Put(card)
		}
	}
}

func (s *deckStack) check(t *testing.T, text string) deckcoverage.Report {
	t.Helper()
	code, raw := s.post(t, "/deck-coverage", "", map[string]string{"text": text})
	if code != http.StatusOK {
		t.Fatalf("check %q: %d %s", text, code, raw)
	}
	var r deckcoverage.Report
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// The report cache keyed a pasted list without its sideboard, so a second
// check answered with the first one's (#9209).
func TestCheckAfterChangingOnlyTheSideboardIsANewReport(t *testing.T) {
	t.Parallel()
	s := newDeckStack(t, true, nil)
	list := "Commander:\n1 " + s.tc.Commander + "\n\nDeck:\n99 Forest\n\nSideboard:\n1 "
	first, second := s.check(t, list+s.tc.Vanilla), s.check(t, list+s.tc.Automated)
	if len(second.Sideboard) != 1 || second.Sideboard[0].Name != s.tc.Automated {
		t.Errorf("sideboard = %+v, want %s", second.Sideboard, s.tc.Automated)
	}
	if third := s.check(t, list+"Testing Baer"); !slices.Equal(third.Unknown, []string{"Testing Baer"}) ||
		third.Suggestions["Testing Baer"] != s.tc.Vanilla {
		t.Errorf("unknown = %v, suggestions = %v", third.Unknown, third.Suggestions)
	}
	// The key a request files under still leaves the sideboard out.
	if first.DeckKey != second.DeckKey {
		t.Errorf("deck keys %s and %s differ", first.DeckKey, second.DeckKey)
	}
}

// #9210: the check reads a name with brackets as a table does (#8798).
func TestCheckFindsACardWithBracketsInItsName(t *testing.T) {
	t.Parallel()
	s := newDeckStack(t, true, withCards(cards.Card{Name: "Erase", TypeLine: "Instant"},
		cards.Card{Name: "Erase (Not the Urza's Legacy One)", TypeLine: "Instant"}))
	r := s.check(t, "1 Erase (Not the Urza's Legacy One)")
	if len(r.Cards) != 1 || r.Cards[0].Name != "Erase (Not the Urza's Legacy One)" {
		t.Errorf("cards = %+v", r.Cards)
	}
}

func TestAPasteWithNoCardIsRefused(t *testing.T) {
	t.Parallel()
	s := newDeckStack(t, true, nil)
	tok, _ := s.person(t, "111", "Alice")
	for _, text := range []string{"# nothing", "-----"} {
		if code, raw := s.post(t, "/deck-coverage", "", map[string]string{"text": text}); code != http.StatusBadRequest || !strings.Contains(raw, "No cards were found") {
			t.Errorf("check %q: %d %s", text, code, raw)
		}
		if code, _, raw := s.save(t, tok, map[string]string{"text": text}); code != http.StatusBadRequest {
			t.Errorf("save %q: %d %s", text, code, raw)
		}
	}
}

// #9207: a link pasted as a list, with or without https://.
func TestAPastedLinkIsReadAsALink(t *testing.T) {
	t.Parallel()
	s := newDeckStack(t, true, nil)
	tok, _ := s.person(t, "111", "Alice")
	if r := s.check(t, "my deck: archidekt.com/decks/424242"); r.DeckName != "Clean Deck" || r.SourceURL != cleanDeckURL {
		t.Errorf("report = %+v", r)
	}
	if code, out, raw := s.save(t, tok, map[string]string{"text": "archidekt.com/decks/424242"}); code != http.StatusCreated || out.Deck.SourceURL != cleanDeckURL {
		t.Errorf("save: %d %s", code, raw)
	}
	code, raw := s.post(t, "/deck-coverage", "", map[string]string{"text": cleanDeckURL + "\n" + needyDeckURL})
	if code != http.StatusBadRequest || !strings.Contains(raw, "one link at a time") {
		t.Errorf("two links: %d %s", code, raw)
	}
}

// #9208: every rewrite of a deck's stored list keeps what its rows said.
func TestASavedDecksListKeepsItsCompanionChoiceArtAndNames(t *testing.T) {
	t.Parallel()
	const erase = "Erase (Not the Urza's Legacy One)"
	s := newDeckStack(t, true, withCards(cards.Card{Name: erase, TypeLine: "Instant"}, cards.Card{Name: "Erase", TypeLine: "Instant"}))
	tok, _ := s.person(t, "111", "Alice")
	want := []deck.Entry{
		{Name: s.tc.Commander, Count: 1, IsCommander: true, Choice: "white", HasChoice: true},
		{Name: s.tc.Vanilla, Count: 1, IsCompanion: true},
		{Name: "Erase", LongName: erase, Count: 1},
		{Name: s.tc.Automated, Count: 1, SetCode: "TST", CollectorNo: "7", Foil: true},
		{Name: s.tc.Basic, Count: 97},
	}
	s.source.decks[cleanDeckURL] = fakeDeck{name: "Kept", entries: want}
	code, out, raw := s.save(t, tok, map[string]string{"url": cleanDeckURL})
	if code != http.StatusCreated {
		t.Fatalf("save: %d %s", code, raw)
	}
	same := func(when string, forests int) {
		t.Helper()
		text := s.deck(t, out.Deck.ID).SourceText
		got, err := deck.ParseText(text)
		if err != nil {
			t.Fatal(err)
		}
		want[4].Count = forests
		if !slices.Equal(got, want) {
			t.Errorf("%s:\n%s\ngot  %+v\nwant %+v", when, text, got, want)
		}
	}
	same("saved from a link", 97)
	if out.Deck.CardCount != 100 {
		t.Errorf("card count = %d, want 100 without the companion", out.Deck.CardCount)
	}

	// The site doesn't know the choice, so a fresh pull arrives without it.
	fresh := slices.Clone(want)
	fresh[0].Choice, fresh[0].HasChoice = "", false
	fresh[4].Count = 96
	s.source.decks[cleanDeckURL] = fakeDeck{name: "Kept", entries: fresh}
	code, prev, raw := s.preview(t, tok, out.Deck.ID, map[string]string{"source": "relink"})
	if code != http.StatusOK {
		t.Fatalf("preview: %d %s", code, raw)
	}
	if code, _, raw := s.confirm(t, tok, out.Deck.ID, map[string]string{"preview_id": prev.PreviewID}); code != http.StatusOK {
		t.Fatalf("confirm: %d %s", code, raw)
	}
	same("updated from its link", 96)
}

// #9206: the line under the headline said the raw fetch error.
func TestAFailedLinkSaysNothingInternal(t *testing.T) {
	srv, l, _, _ := newTestHTTPStackWithCards(t, buildMinimalDeckIndex(t))
	meta, _ := l.Create("FNM")
	resp := postJSON(t, srv, "/games/"+meta.ID.String()+"/join", "", joinRequest{InviteToken: meta.InviteToken, Name: "Alice"})
	var joined sessionResponse
	_ = json.NewDecoder(resp.Body).Decode(&joined)
	resp.Body.Close()
	resp = postJSON(t, srv, "/games/"+meta.ID.String()+"/decks", joined.Token,
		uploadDeckRequest{Source: "https://example.com/decks/1", PlayerID: joined.PlayerID})
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var body struct {
		Error      string           `json:"error"`
		Violations []deck.Violation `json:"violations"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnprocessableEntity || len(body.Violations) != 1 ||
		body.Violations[0].Message != body.Error || strings.Contains(string(raw), "host") {
		t.Errorf("%d %s", resp.StatusCode, raw)
	}
}
