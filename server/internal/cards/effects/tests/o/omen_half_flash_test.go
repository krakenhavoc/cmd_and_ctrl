package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	cardsw "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/w"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Whirlwing Stormbrood has flash; its Omen, Dynamic Soar, is a sorcery with
// only its own characteristics (CR 720.3a, 720.3b), so it waits for a main
// phase. The card is the imported one, so its keywords are Scryfall's.
func TestDynamicSoarIsNotCastAtInstantSpeed(t *testing.T) {
	for face, want := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		c := deck.ToGameCard(cards.Card{
			ID: uuid.New(), OracleID: uuid.MustParse(cardsw.WhirlwingStormbroodOracleID), Layout: game.LayoutAdventure,
			Name: "Whirlwing Stormbrood // Dynamic Soar", Keywords: []string{"Flying", "Flash"},
			CardFaces: []cards.CardFace{
				{Name: "Whirlwing Stormbrood", TypeLine: "Creature — Dragon", ManaCost: "{4}{U}", Power: "4", Toughness: "3",
					OracleText: "Flash\nFlying\nYou may cast sorcery spells and Dragon spells as though they had flash."},
				{Name: "Dynamic Soar", TypeLine: "Sorcery — Omen", ManaCost: "{2}{G}",
					OracleText: "Put three +1/+1 counters on target creature you control. (Then shuffle this card into its owner's library.)"},
			},
		}, false)
		c.Owner, c.Controller = me.ID, me.ID
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		// Still the draw step: no sorcery-speed window is open.
		effectstest.FloatForTest(g, me, "UUGGG")
		p := game.CastSpellParams{Strict: true, Face: face}
		if face == 1 {
			p.Targets = []game.TargetRef{{Kind: game.TargetCard, ID: bear}}
		}
		if err := g.CastSpell(me.ID, c.InstanceID, p); (err == nil) != want {
			t.Errorf("casting face %d in the draw step gave %v, want castable %v", face, err, want)
		}
	}
}
