package game

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// word_prompt_test.go — S82 seam S8-35 (#6479, Q17 (a)): the choose_word
// prompt. An artist answer is checked against the card database and stored
// in its spelling, a letters-only word against the card's bounds; an
// as-enters answer is noted on the permanent and survives a snapshot, a
// resolution-time one reaches the card's keyed tail; the search answers
// only the chooser of an open artist prompt.

type fakeArtists []string

func (f fakeArtists) CanonicalArtist(name string) (string, bool) {
	for _, a := range f {
		if strings.EqualFold(a, strings.TrimSpace(name)) {
			return a, true
		}
	}
	return "", false
}

func (f fakeArtists) SearchArtists(q string, limit int) []string {
	var out []string
	for _, a := range f {
		if strings.Contains(strings.ToLower(a), strings.ToLower(q)) && len(out) < limit {
			out = append(out, a)
		}
	}
	return out
}

func installFakeArtists(t *testing.T, names ...string) {
	t.Helper()
	prev := Artists
	Artists = fakeArtists(names)
	t.Cleanup(func() { Artists = prev })
}

func TestAnArtistChosenAsItEntersIsNotedInTheDatabaseSpelling(t *testing.T) {
	installFakeArtists(t, "Rebecca Guay", "Mark Tedin", "Ron Spencer")
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := pushGateCard(g, "Drawn Together", "Enchantment", "", me.ID)
	var choice uuid.UUID
	g.WithWriteLock(func() {
		choice = g.QueueWordPromptForEffect(WordPrompt{
			Chooser: me.ID, Source: src, Reason: "Drawn Together — choose an artist",
			Vocabulary: WordVocabularyArtist,
		})
	})
	if choice == uuid.Nil {
		t.Fatal("nothing queued")
	}

	// The prompt survives a snapshot round trip with its vocabulary.
	_, restored := roundTrip(t, g)
	var vocab string
	restored.ReadSnapshot(func() {
		for _, c := range restored.PendingChoices {
			if c != nil && c.ID == choice {
				vocab = c.WordVocabulary
			}
		}
	})
	if vocab != WordVocabularyArtist {
		t.Errorf("restored vocabulary = %q", vocab)
	}

	if _, err := g.SearchWordOptions(choice, opp.ID, "guay", 0); !errors.Is(err, ErrNotAWordPick) {
		t.Errorf("an opponent searched: %v", err)
	}
	if got, err := g.SearchWordOptions(choice, me.ID, "re", 0); err != nil || len(got) != 1 || got[0] != "Rebecca Guay" {
		t.Errorf("search = %v, %v", got, err)
	}
	for _, bad := range []string{"Nobody", "", "Rebecca"} {
		if err := g.ResolveWordChoice(choice, me.ID, bad); !errors.Is(err, ErrInvalidParam) {
			t.Errorf("%q: err = %v, want ErrInvalidParam", bad, err)
		}
	}
	if err := g.ResolveWordChoice(choice, opp.ID, "Mark Tedin"); !errors.Is(err, ErrNotTheChooser) {
		t.Errorf("an opponent answered: %v", err)
	}
	if err := g.ResolveWordChoice(choice, me.ID, " rebecca GUAY "); err != nil {
		t.Fatalf("a credited artist was refused: %v", err)
	}
	var got string
	g.ReadSnapshot(func() { got = ChosenArtistOn(findBattlefieldCard(g, src)) })
	if got != "Rebecca Guay" {
		t.Errorf("chosen artist = %q, want the database's spelling", got)
	}
	_, restored = roundTrip(t, g)
	restored.ReadSnapshot(func() { got = ChosenArtistOn(findBattlefieldCard(restored, src)) })
	if got != "Rebecca Guay" {
		t.Errorf("restored chosen artist = %q", got)
	}
	if ChosenLettersWordOn(findBattlefieldCard(g, src)) != "" {
		t.Error("an artist read as a chosen word")
	}
}

var wordTailSeen []string

var wordTestTail = RegisterTail("test/word-prompt-seen", func(_ *Game, o TailOutcome) error {
	wordTailSeen = append(wordTailSeen, o.Tail.Word)
	return nil
})

func TestAWordChosenMidResolutionReachesTheKeyedTail(t *testing.T) {
	wordTailSeen = nil
	g := newActiveGame(t)
	me := g.Seats[0]
	src := pushGateCard(g, "Meddling Kids", "Creature — Human Child", "", me.ID)
	var choice uuid.UUID
	g.WithWriteLock(func() {
		choice = g.QueueWordPromptForEffect(WordPrompt{
			Chooser: me.ID, Source: src, Reason: "choose a word",
			Vocabulary: WordVocabularyLetters, MinLetters: 4,
			Then: KeyedTail{Ref: wordTestTail},
		})
	})
	for _, bad := range []string{"fly", "two words", "draw!", "ab3d", strings.Repeat("a", MaxChosenWordLetters+1)} {
		if err := g.ResolveWordChoice(choice, me.ID, bad); !errors.Is(err, ErrInvalidParam) {
			t.Errorf("%q: err = %v, want ErrInvalidParam", bad, err)
		}
	}
	// The table waiting on the word is a restore point.
	_, restored := roundTrip(t, g)
	if err := restored.ResolveWordChoice(choice, me.ID, "Flying"); err != nil {
		t.Fatalf("restored: %v", err)
	}
	if err := g.ResolveWordChoice(choice, me.ID, "Flying"); err != nil {
		t.Fatalf("ResolveWordChoice: %v", err)
	}
	if len(wordTailSeen) != 2 || wordTailSeen[0] != "Flying" || wordTailSeen[1] != "Flying" {
		t.Errorf("tail saw %q, want the word as typed twice", wordTailSeen)
	}
	var noted []string
	g.ReadSnapshot(func() { noted = findBattlefieldCard(g, src).Notes })
	if len(noted) != 0 {
		t.Errorf("a resolution-time word was noted: %v", noted)
	}
}

func TestWordChoiceAcceptsBoundsAndExclusions(t *testing.T) {
	installFakeArtists(t, "Rebecca Guay", "Mark Tedin")
	upTo4 := &PendingChoice{Kind: PendingChoiceWord, WordVocabulary: WordVocabularyLetters, WordMax: 4}
	notGuay := &PendingChoice{Kind: PendingChoiceWord, WordVocabulary: WordVocabularyArtist, WordExclude: []string{"Rebecca Guay"}}
	for _, tc := range []struct {
		c    *PendingChoice
		in   string
		want bool
	}{
		{upTo4, "ABCD", true},
		{upTo4, "ABCDE", false},
		{upTo4, "a", true},
		{notGuay, "rebecca guay", false},
		{notGuay, "Mark Tedin", true},
	} {
		if _, ok := WordChoiceAccepts(tc.c, tc.in); ok != tc.want {
			t.Errorf("%+v %q: %v, want %v", tc.c.WordVocabulary, tc.in, ok, tc.want)
		}
	}
}

func TestArtByReadsEachCreditedArtist(t *testing.T) {
	c := &Card{Printed: &PrintedFacts{Artist: "Mark Tedin & Ron Spencer"}}
	if !ArtBy(c, "ron spencer") || !ArtBy(c, "Mark Tedin") || ArtBy(c, "Mark") {
		t.Errorf("ArtBy over a shared credit is wrong")
	}
	if ArtBy(&Card{}, "Mark Tedin") {
		t.Error("an object with no printing has art by someone")
	}
	if ArtBy(&Card{FaceDown: true, Printed: &PrintedFacts{Artist: "Mark Tedin"}}, "Mark Tedin") {
		t.Error("a face-down object's art is read")
	}
}

func TestTextHasWordMatchesWholeWords(t *testing.T) {
	text := "Flying\nWhenever a creature's controller can't draw, they lose 2 life. (Players' cards.)"
	for _, tc := range []struct {
		w    string
		want bool
	}{
		{"flying", true}, {"fly", false}, {"creature", true}, {"can", false},
		{"DRAW", true}, {"players", true}, {"life", true}, {"lif", false},
	} {
		if got := TextHasWord(text, tc.w); got != tc.want {
			t.Errorf("TextHasWord(%q) = %v, want %v", tc.w, got, tc.want)
		}
	}
}

func TestRulesTextOfReadsTheDatabaseByOracleID(t *testing.T) {
	prev := OracleRulesText
	OracleRulesText = func(id string) (string, bool) {
		if id == "x" {
			return "Draw a card.", true
		}
		return "", false
	}
	t.Cleanup(func() { OracleRulesText = prev })
	if !RulesTextHasWord(&Card{OracleID: "x"}, "card") {
		t.Error("the database's text was not read")
	}
	if RulesTextHasWord(&Card{OracleID: "x", FaceDown: true}, "card") {
		t.Error("a face-down object has rules text")
	}
	if !RulesTextHasWord(&Card{OracleID: "x", Faces: []Face{{OracleText: "Counter target spell."}}}, "spell") {
		t.Error("the face that is up was not read first")
	}
}

func TestProtectionFromAnArtistReadsTheSourcesPrinting(t *testing.T) {
	tok := ProtectionFromArtist("Rebecca Guay")
	holder := &Card{Keywords: []string{tok}}
	qs := ProtectionQualities(holder)
	if len(qs) != 1 || qs[0].Kind != ProtectionQualityArtist || qs[0].Value != "Rebecca Guay" || qs[0].Kind.String() != "artist" {
		t.Fatalf("qualities = %+v", qs)
	}
	for _, tc := range []struct {
		printed *PrintedFacts
		want    bool
	}{
		{&PrintedFacts{Artist: "rebecca guay"}, true},
		{&PrintedFacts{Artist: "Mark Tedin & Rebecca Guay"}, true},
		{&PrintedFacts{Artist: "Mark Tedin"}, false},
		{nil, false},
	} {
		if got := qs[0].Matches(&Characteristic{SourcePrinted: tc.printed}); got != tc.want {
			t.Errorf("%+v: %v, want %v", tc.printed, got, tc.want)
		}
	}
	if ProtectionFromArtist(" ") != "" {
		t.Error("an empty artist made a token")
	}
}
