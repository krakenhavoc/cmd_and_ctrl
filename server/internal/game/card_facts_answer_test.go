package game

import "testing"

// S82 S11-15 (#6479, Q32 (a)): The Fact Checker's card-facts answer.

func TestParseCardFactsAnswerReadsTheFourParts(t *testing.T) {
	a, ok := ParseCardFactsAnswer(" {1}{w}{U} | Legendary  Creature — Human Wizard | 3 | none ")
	if !ok {
		t.Fatal("refused")
	}
	if a.ManaCost != "{1}{W}{U}" || a.TypeLine != "Legendary Creature — Human Wizard" || a.Power == nil || *a.Power != 3 || a.Toughness != nil {
		t.Fatalf("parsed %+v", a)
	}
	if got := a.String(); got != "{1}{W}{U} | Legendary Creature — Human Wizard | 3 | none" {
		t.Errorf("String() = %q", got)
	}
	if a, ok := ParseCardFactsAnswer("none | Land | none | none"); !ok || a.ManaCost != "" {
		t.Errorf("a land's answer: %+v %v", a, ok)
	}
	for _, sym := range []string{"{W/U}", "{2/G}", "{B/P}", "{G/U/P}", "{C/R}", "{S}", "{X}", "{15}", "{C}"} {
		if _, ok := ParseCardFactsAnswer(sym + " | Instant | none | none"); !ok {
			t.Errorf("symbol %s refused", sym)
		}
	}
	for _, bad := range []string{
		"", "a | b | c", "{Q} | Instant | none | none", "1W | Instant | none | none",
		"{1} | Instant 2 | none | none", "{1} | Instant | x | none", "{1} | Instant | 1000 | none",
	} {
		if _, ok := ParseCardFactsAnswer(bad); ok {
			t.Errorf("%q taken", bad)
		}
	}
}

func TestCardFactsComparisons(t *testing.T) {
	if !SameManaCost("{1}{W}{U}", "{U}{1}{W}") || SameManaCost("{1}{W}", "") || !SameManaCost("", "") {
		t.Error("mana costs")
	}
	if !SameTypeLine("Creature — Human Wizard", "creature - human  wizard") || SameTypeLine("Creature — Human", "Creature — Wizard") {
		t.Error("type lines")
	}
	dfc := Card{TypeLine: "Creature — Human Werewolf // Creature — Werewolf", ManaCost: "{1}{G}"}
	if FrontTypeLine(dfc) != "Creature — Human Werewolf" || FrontManaCost(dfc) != "{1}{G}" {
		t.Errorf("front face: %q %q", FrontTypeLine(dfc), FrontManaCost(dfc))
	}
	split := Card{Layout: LayoutSplit, TypeLine: "Instant // Instant", Faces: []Face{{ManaCost: "{1}{R}"}, {ManaCost: "{1}{U}"}}}
	// CR 709.4b: the halves' costs combined, symbol by symbol.
	if FrontTypeLine(split) != "Instant // Instant" || !SameManaCost(FrontManaCost(split), "{1}{U}{1}{R}") {
		t.Errorf("split: %q %q", FrontTypeLine(split), FrontManaCost(split))
	}
}

func TestWordChoiceAcceptsACardFactsAnswerCanonically(t *testing.T) {
	c := &PendingChoice{Kind: PendingChoiceWord, WordVocabulary: WordVocabularyCardFacts}
	got, ok := WordChoiceAccepts(c, "{G}{1}|creature — bear|2|2")
	if !ok || got != "{G}{1} | creature — bear | 2 | 2" {
		t.Fatalf("got %q %v", got, ok)
	}
	if _, ok := WordChoiceAccepts(c, "Grizzly Bears"); ok {
		t.Error("a name was taken as card facts")
	}
}
