package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const keeperOfDarkPactsOracle = "e21cc22b-d7d0-435d-a87f-6aa8e0b96c9b"

func keeperUpkeep(t *testing.T, g *game.Game, p *game.Player) (lost, drew int) {
	t.Helper()
	life, hand := p.Life, p.Hand.Size()
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	return life - p.Life, p.Hand.Size() - hand
}

// 1, then 2, then 4: the amount doubles each upkeep, and the doubling
// survives the card leaving the battlefield and coming back.
func TestTheKeeperOfDarkPactsDoublesForTheRestOfTheGame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for i := 0; i < 20; i++ {
		effectstest.PushLibraryCard(me, game.Card{Name: "Filler", TypeLine: "Land"})
	}
	keeper := effectstest.PushCatalogPermanent(g, me.ID, "The Keeper of Dark Pacts", "Legendary Creature — Human Wizard", keeperOfDarkPactsOracle, false)
	effectstest.PassTurnsTo(t, g, 1)
	for i, want := range []int{1, 2} {
		lost, drew := keeperUpkeep(t, g, me)
		if lost != want || drew != want {
			t.Fatalf("upkeep %d: lost %d and drew %d, want %d each", i+1, lost, drew, want)
		}
		effectstest.PassTurnsTo(t, g, 1)
	}
	// It leaves and returns: a new object, the same card.
	gy := game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}
	bf := game.ZoneRef{Kind: game.ZoneBattlefield}
	if err := g.MoveCardByID(bf, gy, keeper); err != nil {
		t.Fatalf("to graveyard: %v", err)
	}
	if err := g.MoveCardByID(gy, bf, keeper); err != nil {
		t.Fatalf("back to the battlefield: %v", err)
	}
	if !effectstest.OnBattlefieldByID(g, keeper) {
		t.Fatal("the Keeper did not return")
	}
	lost, drew := keeperUpkeep(t, g, me)
	if lost != 4 || drew != 4 {
		t.Fatalf("after returning: lost %d and drew %d, want 4 each", lost, drew)
	}
}
