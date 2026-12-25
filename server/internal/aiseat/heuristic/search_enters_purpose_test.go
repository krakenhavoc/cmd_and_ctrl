package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_enters_purpose_test.go covers Config.SearchPricesEnters (#8111):
// a search pick onto the battlefield reads the found card's declared
// enters purposes, as the cast does.

var searchPricesEntersOff = func(c *heuristic.Config) { c.SearchPricesEnters = false }

// oldOneEye is the 6/6 trample for {5}{G}{G} whose enters trigger makes a
// 5/5 Tyranid, as the catalog declares it.
func oldOneEye(id string) protocol.CardView {
	c := greenCreature(id, "Old One Eye", "{5}{G}{G}", 6, 6, withAbilities("trample"))
	c.TypeLine = "Legendary Creature — Tyranid"
	c.Purpose = &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 5, CreatureTokenToughness: 5}
	return c
}

// finaleEntersSearch is Finale of Devastation at X=7 putting a creature
// card onto the battlefield, on `lands` Forests, offering Old One Eye and
// a vanilla 7/7 trample of the same cost. dest is the search's
// destination.
func finaleEntersSearch(t *testing.T, lands int, dest string) aiseat.Input {
	t.Helper()
	one := oldOneEye(cardID(1))
	wurm := greenCreature(cardID(2), "Duskdale Wurm", "{5}{G}{G}", 7, 7, withAbilities("trample"))
	wurm.TypeLine = "Creature — Wurm"
	ch := libraryChoice("finale", "Finale of Devastation — search your library for a creature card with mana value X or less and put it onto the battlefield", 1, 1, one, wurm)
	ch.Kind, ch.SearchDest = "search_library", dest
	seats := []protocol.PlayerView{newSeat(0, withLibrary(one, wurm)), newSeat(1), newSeat(2), newSeat(3)}
	return tutorPick(t, seats, forests(lands, 40), "precombat_main", ch)
}

func TestFinaleTakesOldOneEyeForItsTyranid(t *testing.T) {
	const one, wurm = "take Old One Eye", "take Duskdale Wurm"
	in := finaleEntersSearch(t, 9, "battlefield")
	checkPick(t, in, heuristic.New(), one)
	checkPick(t, in, withConfig(searchPricesEntersOff), wurm)
}

// Into the graveyard the Tyranid is never made, and the bigger body stays
// the pick.
func TestAGraveyardSearchReadsNoEntersPurpose(t *testing.T) {
	checkPick(t, finaleEntersSearch(t, 9, "graveyard"), heuristic.New(), "take Duskdale Wurm")
}

func TestSearchPricesEntersIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().SearchPricesEnters {
		t.Error("DefaultConfig: SearchPricesEnters off")
	}
	if heuristic.BaselineConfig().SearchPricesEnters {
		t.Error("BaselineConfig: SearchPricesEnters on")
	}
}
