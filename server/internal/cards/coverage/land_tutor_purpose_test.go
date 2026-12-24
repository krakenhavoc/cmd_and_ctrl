package coverage

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
)

// land_tutor_purpose_test.go — #7632: Purpose.TutorsLandToHand is held to
// the printed card in both directions.
//
//   - A row that declares it finds nothing but lands, so every card its
//     Tutors count is one, and the card prints such a search into the hand.
//   - A card that declares Tutors and prints such a search declares it, or
//     is on landTutorsLeftOut with the reason.

// landTutorsLeftOut is each card that declares Tutors, prints a search for
// nothing but lands into the hand, and does not declare the field, because
// the bot would count a land the cast may not find.
var landTutorsLeftOut = map[string]string{
	"Aang's Journey":         "kicked, it also finds a Shrine card",
	"Analyze the Pollen":     "with evidence collected it finds a creature or land card",
	"Boreas Charger":         "it searches when it leaves the battlefield, not when cast",
	"Dig Up":                 "cast for its cleave cost it finds any card",
	"Elfhame Sanctuary":      "it searches at the upkeep, not when cast",
	"Gift of Estates":        "it searches only if an opponent controls more lands",
	"Hunting Cheetah":        "it searches when it deals damage, not when cast",
	"Oasis of Renewal":       "its other card is a nonland card",
	"Selfie Preservation":    "the land may go onto the battlefield instead",
	"Spirit of the Season":   "it searches only in spring",
	"Sprouting Goblin":       "it searches only if it was kicked",
	"Traverse the Ulvenwald": "with delirium it finds a creature or land card",
}

var (
	landTutorSearch = regexp.MustCompile(`\b(?:search your library(?: and/or graveyard| and graveyard)? for|seek) (.*?)(?:, reveal|, put|, then|, where|\.| and reveal| and put| with different names|$)(.*)`)
	landTutorCycle  = regexp.MustCompile(`\b(?:(?:basic |artifact )?land|plains|island|swamp|mountain|forest)cycling\b`)
	landTutorEnd    = regexp.MustCompile(`\bshuffle\b|\. search your library\b`)
	landTutorWord   = regexp.MustCompile(`[a-z'/-]+`)
	// landTutorNouns are the words that make a searched card a land, and
	// landTutorFiller the ones that say nothing about its kind.
	landTutorNouns  = wordSet("land lands plains island swamp mountain forest gate desert cave planet")
	landTutorFiller = wordSet("a an up to one two three four x of any number basic snow card cards or and and/or with type that equal the difference")
)

func wordSet(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(s) {
		out[w] = true
	}
	return out
}

// printsLandTutorToHand reports whether text prints a search that can find
// nothing but land cards and puts one into the searcher's hand.
func printsLandTutorToHand(text string) bool {
	for _, line := range strings.Split(strings.ToLower(text), "\n") {
		// Cleave's brackets (CR 702.148a) are around words of the text.
		line = strings.NewReplacer("[", "", "]", "").Replace(oracletext.StripReminder(line))
		if landTutorCycle.MatchString(line) {
			return true
		}
		for rest := line; ; {
			m := landTutorSearch.FindStringSubmatch(rest)
			if m == nil {
				break
			}
			rest = m[2]
			if !onlyLandWords(m[1]) {
				continue
			}
			then := m[2]
			if end := landTutorEnd.FindStringIndex(then); end != nil {
				then = then[:end[0]]
			}
			if strings.Contains(then, "into your hand") ||
				strings.Contains(line, "seek "+m[1]) && !strings.Contains(then, "onto the battlefield") {
				return true
			}
		}
	}
	return false
}

// onlyLandWords reports whether what a search asks for can only be a land.
func onlyLandWords(what string) bool {
	land := false
	words := landTutorWord.FindAllString(what, -1)
	for i, w := range words {
		switch {
		case landTutorNouns[w]:
			land = true
		case landTutorFiller[w]:
		case w == "artifact" && i+1 < len(words) && words[i+1] == "land":
		default:
			return false
		}
	}
	return land
}

func TestLandTutorsMatchThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	type seen struct{ prints, tutors, declares bool }
	cards := map[string]*seen{}
	var wrong []string
	declared := 0
	for _, s := range effects.All() {
		base, _, _ := strings.Cut(s.OracleID, "#")
		card, ok := fx[base]
		if !ok {
			continue
		}
		c := cards[card.Name]
		if c == nil {
			c = &seen{}
			for _, f := range card.AllFaces() {
				c.prints = c.prints || printsLandTutorToHand(f.Text)
			}
			cards[card.Name] = c
		}
		for where, p := range specPurposes(s) {
			c.tutors = c.tutors || p.Tutors > 0
			if p.TutorsLandToHand == 0 {
				continue
			}
			c.declares = true
			declared++
			if p.TutorsLandToHand != p.Tutors {
				wrong = append(wrong, fmt.Sprintf("%s %s declares TutorsLandToHand %d of Tutors %d: a search that also finds another card declares none", card.Name, where, p.TutorsLandToHand, p.Tutors))
			}
			if !c.prints {
				wrong = append(wrong, fmt.Sprintf("%s %s declares TutorsLandToHand, and prints no search that finds nothing but a land and puts it into the hand", card.Name, where))
			}
		}
	}
	for name, c := range cards {
		_, left := landTutorsLeftOut[name]
		switch missing := c.prints && c.tutors && !c.declares; {
		case missing && !left:
			wrong = append(wrong, name+" declares Tutors and prints a search for nothing but lands into the hand: declare TutorsLandToHand, or add it to landTutorsLeftOut with the reason")
		case left && !missing:
			wrong = append(wrong, name+" is on landTutorsLeftOut and does not belong there: delete the line")
		}
	}
	for name := range landTutorsLeftOut {
		if cards[name] == nil {
			wrong = append(wrong, name+" is on landTutorsLeftOut and is not in the catalog")
		}
	}
	sort.Strings(wrong)
	for _, w := range wrong {
		t.Error(w)
	}
	if declared < 100 {
		t.Errorf("only %d rows declare TutorsLandToHand; the walk is broken", declared)
	}
}

func TestPrintsLandTutorToHand(t *testing.T) {
	for text, want := range map[string]bool{
		"Search your library for a land card, reveal it, put it into your hand, then shuffle.":                                                                    true,
		"Search your library for up to two basic land cards, reveal those cards, put one onto the battlefield tapped and the other into your hand, then shuffle.": true,
		"When this creature enters, you may search your library for a basic land card or Gate card, reveal it, put it into your hand, then shuffle.":              true,
		"When this creature enters, seek a land card.": true,
		"Plainscycling {2} ({2}, Discard this card: Search your library for a Plains card, reveal it, put it into your hand, then shuffle.)":                                                                            true,
		"Wizardcycling {2} ({2}, Discard this card: Search your library for a Wizard card, reveal it, put it into your hand, then shuffle.)":                                                                            false,
		"Search your library for a card, put that card into your hand, then shuffle.":                                                                                                                                   false,
		"Search your library for a creature or basic land card, reveal it, put it into your hand, then shuffle.":                                                                                                        false,
		"Search your library for an artifact card with a mana ability or a basic land card, reveal it, put it into your hand, then shuffle.":                                                                            false,
		"Search your library for a basic land card, reveal it, then shuffle and put that card on top.":                                                                                                                  false,
		"Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.":                                                                                                                  false,
		"Seek a basic land card and put it onto the battlefield tapped. Then seek a permanent card with mana value equal to the number of lands you control.":                                                           false,
		"Search your library for a basic land card and put it onto the battlefield tapped. Search your library and graveyard for a card named Nissa, Nature's Artisan, reveal it, put it into your hand, then shuffle.": false,
		"Search your library for a nonland card with mana value X, put it into your hand, then shuffle.":                                                                                                                false,
	} {
		if got := printsLandTutorToHand(text); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
}
