package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enters_land_tokens_test.go covers Config.PriceEntersLandTokens (#8079):
// Avenger of Zendikar's enters Plants, one 0/1 for each land the bot
// controls, are priced on the cast and on a search pick.

var entersLandTokensOff = func(c *heuristic.Config) { c.PriceEntersLandTokens = false }

// avengerOfZendikar is the 5/5 for {5}{G}{G} as the catalog declares it.
func avengerOfZendikar(id string) protocol.CardView {
	c := greenCreature(id, "Avenger of Zendikar", "{5}{G}{G}", 5, 5)
	c.TypeLine = "Creature — Elemental"
	c.Purpose = &protocol.PurposeView{TokensCounted: "lands_you_control", CreatureTokenPower: 0, CreatureTokenToughness: 1}
	return c
}

// finaleSearch is bot85's seed 8500100 T13 window (#8079): Finale of
// Devastation puts a creature card onto the battlefield, the bot on
// `lands` Forests with an empty hand, and the search offers Avenger of
// Zendikar and Rampaging Baloths (6/6 trample for {4}{G}{G}).
func finaleSearch(t *testing.T, lands int) aiseat.Input {
	t.Helper()
	avenger := avengerOfZendikar(cardID(1))
	baloths := greenCreature(cardID(2), "Rampaging Baloths", "{4}{G}{G}", 6, 6, withAbilities("trample"))
	baloths.TypeLine = "Creature — Beast"
	ch := libraryChoice("finale", "Finale of Devastation — search your library for a creature card with mana value X or less and put it onto the battlefield", 1, 1, avenger, baloths)
	ch.Kind, ch.SearchDest = "search_library", "battlefield"
	seats := []protocol.PlayerView{newSeat(0, withLibrary(avenger, baloths)), newSeat(1), newSeat(2), newSeat(3)}
	return tutorPick(t, seats, forests(lands, 40), "precombat_main", ch)
}

func TestFinaleAtTwentyTwoLandsTakesAvengerOfZendikar(t *testing.T) {
	const avenger, baloths = "take Avenger of Zendikar", "take Rampaging Baloths"
	in := finaleSearch(t, 22)
	checkPick(t, in, heuristic.New(), avenger)
	checkPick(t, in, withConfig(entersLandTokensOff), baloths)
	// On two lands the Plants are two 0/1s, and the bigger body stays the pick.
	checkPick(t, finaleSearch(t, 2), heuristic.New(), baloths)
}

// rankAvengerCast is the price of casting Avenger of Zendikar from hand in
// the bot's main phase with `n` lands out.
func rankAvengerCast(t *testing.T, cfg heuristic.Config, n int) float64 {
	t.Helper()
	avenger := avengerOfZendikar(cardID(1))
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(60), withHand(avenger)), newSeat(1)},
		withTurn(9, 0, "precombat_main"), withBattlefield(lands(n)...))
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), input(0, v, passMove(0), castMove(t, 0, avenger.InstanceID, "Cast Avenger of Zendikar"))) {
		if r.Index == 1 {
			return r.Value
		}
	}
	t.Fatal("cast not ranked")
	return 0
}

// The cast is worth more with more lands, and with the switch off it is
// the plain 5/5 at any land count.
func TestAvengerOfZendikarsCastCountsItsPlants(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.PriceEntersLandTokens = false
	seven, fifteen := rankAvengerCast(t, on, 7), rankAvengerCast(t, on, 15)
	offSeven, offFifteen := rankAvengerCast(t, off, 7), rankAvengerCast(t, off, 15)
	if !(seven > offSeven) || !(fifteen > seven+3) {
		t.Errorf("on: %.2f at 7 lands, %.2f at 15; off %.2f at 7: want the Plants priced and rising with the lands", seven, fifteen, offSeven)
	}
	if d := offFifteen - offSeven; d > 0.5 || d < -0.5 {
		t.Errorf("off: %.2f at 7 lands, %.2f at 15: want the body alone at either count", offSeven, offFifteen)
	}
}

func TestPriceEntersLandTokensIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PriceEntersLandTokens {
		t.Error("DefaultConfig: PriceEntersLandTokens off")
	}
	if heuristic.BaselineConfig().PriceEntersLandTokens {
		t.Error("BaselineConfig: PriceEntersLandTokens on")
	}
}
