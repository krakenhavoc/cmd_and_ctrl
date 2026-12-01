package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// conspiracy_deck_test.go — conspiracies that change what a deck may hold,
// read off the deck's sideboard (ADR 0227's 2026-11-30 amendment).
//
//	CR 903.5a: Each deck must contain exactly 100 cards, including its
//	commander. In other words, the minimum deck size and the maximum deck
//	size are both 100.
//	CR 100.2a: In constructed play … each deck has a minimum deck size of 60
//	cards.

const (
	proclamationText = "(Start the game with this conspiracy face up in the command zone.)\nYour minimum deck size is reduced by five."
	realmText        = "(Start the game with this conspiracy face up in the command zone.)\nYour starting deck can't have basic land cards and your starting hand size is five.\nExile a card from your hand: This turn, you may play basic lands from outside the game.\nBasic lands you control have \"{T}: Add one mana of any color.\""
)

func conspiracyRow(name, text string) cards.Card {
	c := basicLegal(name, "Conspiracy")
	c.OracleText = text
	c.Legalities = map[string]string{"commander": "not_legal"}
	return c
}

// commanderDeckOf is a commander and n-1 other cards (n in all), with
// `side` as the sideboard. The other cards are nonbasic so a Sovereign's
// Realm deck is legal; each is a distinct name (singleton).
func commanderDeckOf(n int, side ...cards.Card) *List {
	list := &List{Commanders: []cards.Card{basicLegal("Commander", "Legendary Creature — Human", "W")}}
	for i := 1; i < n; i++ {
		list.Mainboard = append(list.Mainboard, basicLegal("Card "+string(rune('A'+i%26))+string(rune('a'+i/26)), "Artifact", "W"))
	}
	list.Sideboard = side
	return list
}

// seatable is Validate's answer as the lobby reads it: the sideboard note is a
// warning, never a refusal (ADR 0191).
func seatable(err error) error {
	ve, ok := err.(*ValidationError)
	if !ok {
		return err
	}
	for _, v := range ve.Violations {
		if v.Code != CodeSideboardUnsupported {
			return err
		}
	}
	return nil
}

// Advantageous Proclamation: "Your minimum deck size is reduced by five." In
// Commander that is 95 to 100 cards; each copy lowers it five more.
func TestAdvantageousProclamationLowersTheMinimumDeckSizeByFive(t *testing.T) {
	proc := conspiracyRow("Advantageous Proclamation", proclamationText)
	if err := seatable(Validate(commanderDeckOf(95, proc), game.FormatCommander)); err != nil {
		t.Errorf("a 95-card deck with Advantageous Proclamation: %v", err)
	}
	if err := seatable(Validate(commanderDeckOf(100, proc), game.FormatCommander)); err != nil {
		t.Errorf("a 100-card deck with Advantageous Proclamation: %v", err)
	}
	assertHasViolation(t, Validate(commanderDeckOf(94, proc), game.FormatCommander), CodeWrongCardCount)
	// The maximum is still 100 (CR 903.5a).
	assertHasViolation(t, Validate(commanderDeckOf(101, proc), game.FormatCommander), CodeWrongCardCount)
	// Without it, 95 is too few.
	assertHasViolation(t, Validate(commanderDeckOf(95), game.FormatCommander), CodeWrongCardCount)
	// Two copies: 90.
	if err := seatable(Validate(commanderDeckOf(90, proc, conspiracyRow("Advantageous Proclamation", proclamationText)), game.FormatCommander)); err != nil {
		t.Errorf("a 90-card deck with two Advantageous Proclamations: %v", err)
	}
}

// Sovereign's Realm: "Your starting deck can't have basic land cards."
func TestSovereignsRealmBarsBasicLandCardsFromTheDeck(t *testing.T) {
	realm := conspiracyRow("Sovereign's Realm", realmText)
	if err := seatable(Validate(commanderDeckOf(100, realm), game.FormatCommander)); err != nil {
		t.Errorf("a deck with no basic land card: %v", err)
	}
	list := commanderDeckOf(99, realm)
	list.Mainboard = append(list.Mainboard, basicLegal("Plains", "Basic Land — Plains", "W"))
	assertHasViolation(t, Validate(list, game.FormatCommander), CodeBasicLandNotAllowed)
	// The same deck without the conspiracy is legal.
	list.Sideboard = nil
	if err := seatable(Validate(list, game.FormatCommander)); err != nil {
		t.Errorf("a basic land without Sovereign's Realm: %v", err)
	}
}

// A conspiracy in the main deck is not one the game puts in the command zone
// (ADR 0227 §2): its text changes nothing here either.
func TestAConspiracyOutsideTheSideboardChangesNoDeckRule(t *testing.T) {
	list := commanderDeckOf(95)
	list.Mainboard = append(list.Mainboard, conspiracyRow("Advantageous Proclamation", proclamationText))
	assertHasViolation(t, Validate(list, game.FormatCommander), CodeWrongCardCount)
}
