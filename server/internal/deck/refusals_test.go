package deck

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func refusalIndex() *cards.Index {
	idx := cards.NewIndex()
	for _, c := range []cards.Card{
		{Name: "Azorius Leader", TypeLine: "Legendary Creature — Human", ColorIdentity: []string{"W", "U"}},
		{Name: "Plains", TypeLine: "Basic Land — Plains", ColorIdentity: []string{"W"}},
		{Name: "Doom Blade", TypeLine: "Instant", ColorIdentity: []string{"B"}},
		{Name: "Sol Ring", TypeLine: "Artifact"},
		{Name: "Black Lotus", TypeLine: "Artifact", Legalities: map[string]string{"commander": "banned"}},
		{Name: `"Ach! Hans, Run!"`, TypeLine: "Enchantment"},
	} {
		c.ID, c.OracleID = uuid.New(), uuid.New()
		if c.Legalities == nil {
			c.Legalities = map[string]string{"commander": "legal"}
		}
		idx.Put(c)
	}
	return idx
}

func refusalsOf(t *testing.T, src string) []Violation {
	t.Helper()
	entries, err := ParseText(src)
	if err != nil {
		t.Fatal(err)
	}
	list, err := Resolve(refusalIndex(), "", entries)
	if err != nil {
		t.Fatal(err)
	}
	return violationsOf(t, Validate(list, game.FormatCommander))
}

// Each copy of a refused card used to add the same line, and a client that
// keys its list on the text stopped there (#9203).
func TestARefusedCardIsListedOnceHoweverManyCopies(t *testing.T) {
	vs := refusalsOf(t, "Commander:\n1 Azorius Leader\n\nDeck:\n93 Plains\n3 Black Lotus\n3 Doom Blade")
	seen := map[Violation]bool{}
	for _, v := range vs {
		if seen[v] {
			t.Errorf("listed twice: %+v", v)
		}
		seen[v] = true
	}
	if len(vs) != 4 { // each card's own refusal, and each card's copies
		t.Errorf("violations = %+v", vs)
	}
}

func TestARefusalSaysWhatToChange(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"Commander:\n1 Azorius Leader\n\nDeck:\n91 Plains", "The deck has 92 cards and needs 100, counting the commander: add 8"},
		{"Commander:\n1 Azorius Leader\n\nDeck:\n102 Plains", "The deck has 103 cards and needs 100, counting the commander: cut 3"},
		{"100 Plains", `put its name on a line under "Commander:"`},
		{"Commander:\n1 Azorius Leader\n\nDeck:\n98 Plains\n1 Doom Blade", `"Doom Blade" has black in its color identity, and your commander's is white and blue: take it out`},
		{"Commander:\n1 Azorius Leader\n\nDeck:\n98 Plains\n1 Black Lotus", `"Black Lotus" is banned in Commander: take it out`},
	} {
		vs := refusalsOf(t, tc.src)
		if len(vs) != 1 || !strings.Contains(vs[0].Message, tc.want) {
			t.Errorf("%q: %+v, want one saying %q", tc.src, vs, tc.want)
		}
	}
}

func TestAnUnknownNameIsListedOnceWithASuggestion(t *testing.T) {
	entries, err := ParseText("1 Sol Rnig\n1 sol rnig\n1 Zzyzx Road")
	if err != nil {
		t.Fatal(err)
	}
	_, err = Resolve(refusalIndex(), "", entries)
	var uce *UnknownCardError
	if !errors.As(err, &uce) {
		t.Fatalf("err = %v", err)
	}
	vs := uce.Violations()
	if len(vs) != 2 || vs[0].Message != `No card is called "Sol Rnig". Did you mean Sol Ring?` ||
		!strings.Contains(vs[1].Message, "Check the spelling") {
		t.Errorf("violations = %+v", vs)
	}
	if s := uce.Summary(); strings.Contains(s, "Rnig") || !strings.HasPrefix(s, "2 names") {
		t.Errorf("summary = %q", s)
	}
}

func TestLinkIn(t *testing.T) {
	const link = "https://archidekt.com/decks/123"
	for _, tc := range []struct {
		src, want string
		many      bool
	}{
		{src: link, want: link},
		{src: "archidekt.com/decks/123", want: link},
		{src: "WWW.archidekt.com/decks/123/my-deck\n", want: "https://WWW.archidekt.com/decks/123/my-deck"},
		{src: "my deck: <https://archidekt.com/decks/123>.", want: link},
		{src: link + "\n" + link, want: link},
		{src: link + "\nhttps://archidekt.com/decks/456", many: true},
		{src: "// from " + link + "\n1 Sol Ring"},
		{src: "https://example.com/decks/123"},
		{src: "archidekt.com/about"},
		{src: "Sol Ring"},
		{src: ""},
	} {
		got, ok, err := LinkIn(tc.src)
		if ok != (tc.want != "") || (ok && got != tc.want) || errors.Is(err, ErrManyDeckLinks) != tc.many {
			t.Errorf("LinkIn(%q) = %q, %v, %v", tc.src, got, ok, err)
		}
	}
	if ref, err := ParseDeckURL("archidekt.com/decks/123"); err != nil || ref.URL() != link {
		t.Errorf("ParseDeckURL without a scheme = %+v, %v", ref, err)
	}
}

func TestACountLastAndAQuotedNameAreRead(t *testing.T) {
	idx := refusalIndex()
	for src, want := range map[string]string{
		"Sol Ring x1":            "Sol Ring",
		"Sol Ring X2":            "Sol Ring",
		`1 "Sol Ring"`:           "Sol Ring",
		"“Sol Ring”":             "Sol Ring",
		`1 "Sol Ring" (C21) 263`: "Sol Ring",
		`1 "Ach! Hans, Run!"`:    `"Ach! Hans, Run!"`,
	} {
		entries, err := ParseText(src)
		if err != nil || len(entries) != 1 {
			t.Errorf("%s: %+v, %v", src, entries, err)
			continue
		}
		if c, ok := entries[0].Find(idx); !ok || c.Name != want {
			t.Errorf("%s: found %q, %v", src, c.Name, ok)
		}
		if n := entries[0].Count; (n == 2) != strings.HasSuffix(src, "X2") {
			t.Errorf("%s: count %d", src, n)
		}
	}
}
