package decks

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
)

// #7509: a declared card whose name resolved to a different card used to
// load without a word, because the check only looked at names it knew.
func TestCheckOracleIDsRefusesADeclaredCardThatResolvedToAnother(t *testing.T) {
	want := uuid.New()
	d := Deck{ID: "t", Mainboard: []Card{{Name: "Exsanguinate", OracleID: want.String()}}}

	right := &deck.List{Mainboard: []cards.Card{{Name: "Exsanguinate", OracleID: want}}}
	if err := d.checkOracleIDs(right); err != nil {
		t.Errorf("the declared card was refused: %v", err)
	}
	wrong := &deck.List{Mainboard: []cards.Card{{Name: "Stensian Sanguinist // Exsanguinate", OracleID: uuid.New()}}}
	if err := d.checkOracleIDs(wrong); err == nil || !strings.Contains(err.Error(), "Exsanguinate") {
		t.Errorf("a different card under the declared name loaded: %v", err)
	}
}
