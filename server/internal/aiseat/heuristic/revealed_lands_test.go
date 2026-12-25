package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// revealed_lands_test.go — #8056: a "reveal the top N, lands to your hand"
// (Mulch, RevealsLandsToHand) is priced at the lands it is expected to find,
// and the first as the turn's land drop at the chance it finds one.

// mulchRank prices a Mulch-like reveal for seat 0 with four Forests, a
// six-drop in hand, `played` land drops used and a library of lib cards.
func mulchRank(t *testing.T, on bool, played, lib int, extra, grave []protocol.CardView) float64 {
	t.Helper()
	ps := protocol.PurposeView{RevealsLandsToHand: 4}
	mulch := spell(cardID(20), 0, "Reveal Lands", "{1}{G}")
	mulch.TypeLine, mulch.Purpose = "Sorcery", &ps
	six := creature(cardID(21), 0, "Six Drop", 6, 6)
	six.ManaCost = "{4}{G}{G}"
	var bf []protocol.CardView
	for i := range 4 {
		bf = append(bf, planForest(cardID(i+1)))
	}
	hand := append([]protocol.CardView{mulch, six}, extra...)
	seat := func(p *protocol.PlayerView) {
		p.LandDropsPerTurn, p.LandsPlayedThisTurn = 1, played
		p.Library.Count = lib
		p.Graveyard.Cards = grave
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...), seat), newSeat(1)},
		withTurn(4, 0, "precombat_main"), withBattlefield(bf...))
	in := input(0, v, passMove(0), stampedCast(t, cardID(20), "Cast Reveal Lands", "{1}{G}"))
	cfg := heuristic.DefaultConfig()
	cfg.PriceRevealedLands = on
	return rankValue(t, heuristic.NewWithConfig(cfg), in, "Cast Reveal Lands")
}

func TestARevealForLandsIsPricedAtTheLandsItFinds(t *testing.T) {
	gain := func(played, lib int, extra, grave []protocol.CardView) float64 {
		return mulchRank(t, true, played, lib, extra, grave) - mulchRank(t, false, played, lib, extra, grave)
	}
	drop := gain(0, 86, nil, nil)
	noDrop := gain(1, 86, nil, nil)
	if noDrop <= 0 {
		t.Errorf("with the drop used the lands it finds add %+.2f, want more than zero", noDrop)
	}
	if drop <= noDrop {
		t.Errorf("with a drop to fill it adds %+.2f, want more than the %+.2f it adds with none", drop, noDrop)
	}
	if held := gain(0, 86, []protocol.CardView{planForest(cardID(50))}, nil); held >= drop {
		t.Errorf("with a land in hand it adds %+.2f, want less than %+.2f", held, drop)
	}
	// Lands it can see in its graveyard are not in the library.
	var grave []protocol.CardView
	for i := range 12 {
		grave = append(grave, planForest(cardID(60+i)))
	}
	if thin := gain(1, 86, nil, grave); thin >= noDrop {
		t.Errorf("with twelve lands in the graveyard it adds %+.2f, want less than %+.2f", thin, noDrop)
	}
	if empty := gain(0, 0, nil, nil); empty != 0 {
		t.Errorf("with an empty library it adds %+.2f, want nothing", empty)
	}
}
