package deck

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// whirlwingStormbrood is the TDM omen card as Scryfall ships it: flash and
// flying on the Dragon, and on the card-level list.
func whirlwingStormbrood() cards.Card {
	return cards.Card{
		ID: uuid.New(), OracleID: uuid.MustParse("4fbfc814-df10-4d61-ada9-c96cc8ee8d8c"), Layout: game.LayoutAdventure,
		Name: "Whirlwing Stormbrood // Dynamic Soar", Keywords: []string{"Flying", "Flash"},
		CardFaces: []cards.CardFace{
			{Name: "Whirlwing Stormbrood", TypeLine: "Creature — Dragon", ManaCost: "{4}{U}", Power: "4", Toughness: "3",
				OracleText: "Flash\nFlying\nYou may cast sorcery spells and Dragon spells as though they had flash."},
			{Name: "Dynamic Soar", TypeLine: "Sorcery — Omen", ManaCost: "{2}{G}",
				OracleText: "Put three +1/+1 counters on target creature you control. (Then shuffle this card into its owner's library.)"},
		},
	}
}

// An omen spell has only its alternative characteristics (CR 720.3b, the
// Adventure's CR 715.3b): Dynamic Soar has neither the Dragon's flash nor
// its flying, and the card has both again everywhere else (CR 720.4).
func TestAnAdventureOrOmenHalfHasNoKeywordOfTheCreature(t *testing.T) {
	c := ToGameCard(whirlwingStormbrood(), false)
	if !game.HasKeyword(&c, "flash") || !game.HasKeyword(&c, "flying") {
		t.Errorf("the Dragon's keywords = %v, want flash and flying", c.Keywords)
	}
	c.SetFace(1)
	if len(c.Keywords) != 0 {
		t.Errorf("Dynamic Soar has %v, want no keywords", c.Keywords)
	}
	c.SetFace(0)
	if !game.HasKeyword(&c, "flash") || !game.HasKeyword(&c, "flying") {
		t.Errorf("back on the Dragon, keywords = %v, want flash and flying", c.Keywords)
	}
}
