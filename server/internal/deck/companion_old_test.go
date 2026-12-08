package deck

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP10 seam S10-03: The Companion of the Wilds' Old Companion
// condition, judged by the printing each deck row names.

func oldCompanionDeck(main ...cards.Card) *List {
	cmd := basicLegal("Five Colour Commander", "Legendary Creature — Dragon", "W", "U", "B", "R", "G")
	cmd.SetCode = "woc"
	list := &List{Commanders: []cards.Card{cmd}}
	for range 99 - len(main) {
		filler := basicLegal("Filler", "Artifact Creature — Golem")
		filler.SetCode = "woe"
		list.Mainboard = append(list.Mainboard, filler)
	}
	list.Mainboard = append(list.Mainboard, main...)
	comp := basicLegal("The Companion of the Wilds", "Legendary Creature — Beast Noble")
	comp.OracleID = uuid.MustParse(companionOfTheWildsOracleID)
	comp.SetCode = "unk"
	comp.OracleText = "Old Companion — Your starting deck contains only cards from WOE, WOC, and playtest cards. (You may cast this from outside the game if this is companion without paying {3} first.)"
	list.Companion = &comp
	return list
}

func oldCompanionViolations(t *testing.T, list *List) []Violation {
	t.Helper()
	err := Validate(list, game.FormatCommander)
	ve, ok := err.(*ValidationError)
	if !ok {
		return nil
	}
	var out []Violation
	for _, v := range ve.Violations {
		if v.Code == CodeUnsupportedMechanic {
			t.Fatalf("The Companion of the Wilds refused as unsupported: %s", v.Message)
		}
		if v.Code == CodeCompanionConditionNotMet {
			out = append(out, v)
		}
	}
	return out
}

func TestOldCompanionPassesWithWOEWOCAndPlaytestPrintings(t *testing.T) {
	playtest := basicLegal("Playtest Card", "Creature — Test")
	playtest.SetCode = "cmb2"
	playtest.PromoTypes = []string{"playtest"}
	land := basicLegal("Forest", "Basic Land — Forest")
	land.SetCode = "woe"
	if vs := oldCompanionViolations(t, oldCompanionDeck(playtest, land)); len(vs) != 0 {
		t.Fatalf("violations %+v, want none", vs)
	}
}

// The printing decides: the same card named from another set breaks the
// condition, a basic land included.
func TestOldCompanionRefusesAPrintingFromAnotherSet(t *testing.T) {
	other := basicLegal("Bear", "Creature — Bear")
	other.SetCode = "m21"
	land := basicLegal("Forest", "Basic Land — Forest")
	land.SetCode = "fdn"
	vs := oldCompanionViolations(t, oldCompanionDeck(other, land))
	if len(vs) != 2 {
		t.Fatalf("violations %+v, want the Bear and the Forest", vs)
	}
}

// The commander is part of the starting deck (CR 702.139b).
func TestOldCompanionJudgesTheCommanderToo(t *testing.T) {
	list := oldCompanionDeck()
	list.Commanders[0].SetCode = "cmm"
	if vs := oldCompanionViolations(t, list); len(vs) != 1 {
		t.Fatalf("violations %+v, want the commander", vs)
	}
}
