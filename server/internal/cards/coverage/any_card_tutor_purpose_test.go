package coverage

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// any_card_tutor_purpose_test.go — #8588: Purpose.TutorsAnyCard, the
// searches that can find any card and put it into the hand or on top of
// the library. The bot counts such a tutor in its own hand as an out to a
// wipe (heuristic/wipe_outs.go), so a declaration on a search with a card
// type in it would make the bot think it holds an out it does not.
//
//   - A row that declares TutorsAnyCard is on a card that prints an
//     any-card search into the hand or onto the top.
//   - A card that prints one and declares Tutors declares TutorsAnyCard,
//     or is on anyCardTutorsLeftOut with the reason.

// anyCardTutorsLeftOut is each card that declares Tutors and prints an
// any-card search into the hand or onto the top, and does not declare
// TutorsAnyCard, with the reason.
var anyCardTutorsLeftOut = map[string]string{
	"Rhystic Tutor":                    "any player may pay {2}, and then there is no search",
	"Gamble":                           "the card found may be the one discarded at random",
	"Beseech the Mirror":               "the card found is exiled, not put into the hand",
	"Distant Memories":                 "an opponent decides whether the card found goes to the hand",
	"Library of Lat-Nam":               "an opponent chooses the mode",
	"Infernal Tutor":                   "it finds any card only while its controller is hellbent",
	"Profane Tutor":                    "cast from the hand, it is suspended for two turns",
	"Emeritus of Woe // Demonic Tutor": "the spell is cast only once the creature prepares it",
	"I Call on the Ancient Magics":     "a scheme, never in a hand",
	// The search is an ability of the permanent, not the cast's.
	"Cool but Rude":         "a level 3 trigger of the Class",
	"Hour of Victory":       "an activated ability at max speed",
	"Johnny, Combo Player":  "an activated ability",
	"Planar Portal":         "an activated ability",
	"Ring of Three Wishes":  "an activated ability",
	"Sidisi, Undead Vizier": "an exploit trigger",
	"Wishclaw Talisman":     "an activated ability",
	"Witty Demon":           "a conditional enter trigger",
}

// anyCardTutorRe is a search for any card, one or more of them.
var anyCardTutorRe = regexp.MustCompile(`search(?:es)? (?:your|their) library for (?:a card|two cards|up to x cards)(?:[,.]| and | then )`)

// printsAnyCardTutor reports whether text prints a search for any card
// whose card goes into the hand or onto the top of the library.
func printsAnyCardTutor(text string) bool {
	t := strings.ToLower(text)
	for _, loc := range anyCardTutorRe.FindAllStringIndex(t, -1) {
		rest := t[loc[1]:]
		if i := strings.Index(rest, "\n"); i >= 0 {
			rest = rest[:i]
		}
		if strings.Contains(rest, "into your hand") || strings.Contains(rest, "on top") ||
			strings.Contains(rest, "put one into your hand") {
			return true
		}
	}
	return false
}

func TestAnyCardTutorsMatchThePrintedCard(t *testing.T) {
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
				c.prints = c.prints || printsAnyCardTutor(f.Text)
			}
			cards[card.Name] = c
		}
		for where, p := range specPurposes(s) {
			c.tutors = c.tutors || p.Tutors > 0
			if p.TutorsAnyCard == 0 {
				continue
			}
			c.declares = true
			declared++
			if !c.prints {
				wrong = append(wrong, fmt.Sprintf("%s %s declares TutorsAnyCard, and prints no search for any card into the hand or onto the top", card.Name, where))
			}
		}
	}
	for name, c := range cards {
		_, left := anyCardTutorsLeftOut[name]
		switch missing := c.prints && c.tutors && !c.declares; {
		case missing && !left:
			wrong = append(wrong, name+" declares Tutors and prints a search for any card into the hand or onto the top: declare TutorsAnyCard, or add it to anyCardTutorsLeftOut with the reason")
		case left && !missing:
			wrong = append(wrong, name+" is on anyCardTutorsLeftOut and does not belong there: delete the line")
		}
	}
	for name := range anyCardTutorsLeftOut {
		if cards[name] == nil {
			wrong = append(wrong, name+" is on anyCardTutorsLeftOut and is not in the catalog")
		}
	}
	sort.Strings(wrong)
	for _, w := range wrong {
		t.Error(w)
	}
	if declared < 10 {
		t.Errorf("only %d rows declare TutorsAnyCard; the walk is broken", declared)
	}
}

func TestPrintsAnyCardTutor(t *testing.T) {
	for text, want := range map[string]bool{
		"Search your library for a card, put that card into your hand, then shuffle.":                                true,
		"Search your library for a card, then shuffle and put that card on top. You lose 2 life.":                    true,
		"Search your library for two cards. Put one into your hand and the other into your graveyard. Then shuffle.": true,
		"Search your library for up to X cards, put those cards into your hand, then shuffle.":                       true,
		"Search your library for an instant or sorcery card, reveal it, then shuffle and put that card on top.":      false,
		"Search your library for a creature card, reveal it, then shuffle and put the card on top.":                  false,
		"Search your library for a card, exile it face down, then shuffle.":                                          false,
		"Search your library for a card named Rat Colony, reveal it, put it into your hand, then shuffle.":           false,
		"Search your library for a card with mana value 3 or less, reveal it, put it into your hand, then shuffle.":  false,
	} {
		if got := printsAnyCardTutor(text); got != want {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}
