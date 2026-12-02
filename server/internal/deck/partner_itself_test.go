package deck

import (
	"errors"
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// partner_itself_test.go — "Partner with itself" (Mothers Yamazaki, S82 gap
// batch d136, #5465): the card names itself, so two copies are a partner pair,
// and "a Commander deck can include two of this card".

func mothersCard() cards.Card {
	c := basicLegal("Mothers Yamazaki", "Legendary Creature — Human Samurai", "R", "W")
	c.OracleText = "Partner with itself (When this enters, target player may put Mothers Yamazaki into their hand from their library, then shuffle. A Commander deck can include two of this card, and they can be your commanders.)\nAs long as you control exactly two permanents named Mothers Yamazaki, the \"legend rule\" doesn't apply to them, and Samurai you control get +2/+2 and have vigilance and haste."
	return c
}

func TestPartnerWithItselfNamesTheCardItself(t *testing.T) {
	got := partnerWithNamesIn(mothersCard().OracleText)
	if len(got) != 1 || got[0] != "itself" {
		t.Fatalf("partnerWithNamesIn = %q, want [itself]", got)
	}
}

func TestTwoMothersYamazakiAreAPartnerPair(t *testing.T) {
	a, b := mothersCard(), mothersCard()
	if !pairedBy(a, b) {
		t.Fatal("two Mothers Yamazaki are not a partner pair")
	}
	if err := Validate(pairDeck(a, b), game.FormatCommander); err != nil {
		t.Errorf("Validate refused two Mothers Yamazaki as commanders: %v", err)
	}
}

func TestMothersYamazakiDoesNotPartnerWithAnotherCard(t *testing.T) {
	if pairedBy(mothersCard(), samCard()) || pairedBy(samCard(), mothersCard()) {
		t.Error("Mothers Yamazaki partnered with another card")
	}
}

// oneCommanderDeck is a 100-card deck on one R/W commander whose other cards are
// the given extras and then filler.
func oneCommanderDeck(extras ...cards.Card) *List {
	list := &List{Commanders: []cards.Card{basicLegal("Boss", "Legendary Creature — Human", "R", "W")}}
	list.Mainboard = append(list.Mainboard, extras...)
	for i := 0; len(list.Mainboard) < 99-60; i++ {
		list.Mainboard = append(list.Mainboard, basicLegal(fmt.Sprintf("Spell %d", i), "Instant", "W"))
	}
	plains := basicLegal("Plains", "Basic Land — Plains", "W")
	for len(list.Mainboard) < 99 {
		list.Mainboard = append(list.Mainboard, plains)
	}
	return list
}

func TestADeckMayHaveTwoMothersYamazakiAndNoMore(t *testing.T) {
	if err := Validate(oneCommanderDeck(mothersCard(), mothersCard()), game.FormatCommander); err != nil {
		t.Errorf("Validate refused two Mothers Yamazaki: %v", err)
	}
	err := Validate(oneCommanderDeck(mothersCard(), mothersCard(), mothersCard()), game.FormatCommander)
	if err == nil {
		t.Fatal("Validate accepted three Mothers Yamazaki")
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("error %T, want a ValidationError: %v", err, err)
	}
}
