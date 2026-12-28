package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spent_color_returns_test.go covers Config.ReturnReadsSpentColor (#8937):
// Torrent of Souls returns a creature card only if {B} was spent on its
// {4}{B/R}, so the bot credits the return only when black can pay.

func TestIssue8937Switch(t *testing.T) {
	if !heuristic.DefaultConfig().ReturnReadsSpentColor {
		t.Error("want ReturnReadsSpentColor on in DefaultConfig")
	}
	if heuristic.BaselineConfig().ReturnReadsSpentColor {
		t.Error("want ReturnReadsSpentColor off in BaselineConfig")
	}
}

func torrentOfSouls(id string, pu *protocol.PurposeView, target string) protocol.CardView {
	c := sorcery(id, 0, "Torrent of Souls", "{4}{B/R}", pu)
	c.LegalTargets = &protocol.LegalTargetsView{Min: 0, Max: 1, Cards: []string{target}}
	return c
}

// torrentInput is seat 0 at 40 life with Torrent of Souls in hand, Grave
// Titan in its graveyard and lands on the battlefield, offered the cast
// at the Titan.
func torrentInput(t *testing.T, pu *protocol.PurposeView, lands []protocol.CardView) aiseat.Input {
	t.Helper()
	titan := fatty(cardID(20), "Grave Titan", 6)
	card := torrentOfSouls(cardID(1), pu, titan.InstanceID)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(card), withGraveyard(titan)), newSeat(1)},
		withBattlefield(lands...), withTurn(8, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, card.InstanceID, "Cast it", cardTarget(titan.InstanceID)))
}

func TestTorrentOfSoulsReturnNeedsBlack(t *testing.T) {
	terms := returnsUnder(protocol.ReturnTermsView{SpentColor: "B"})
	off := withConfig(func(c *heuristic.Config) { c.ReturnReadsSpentColor = false })
	black := swamps(6, 100)
	red := mountains(6, 100)
	tappedBlack := append(mountains(5, 100), swamps(1, 110)...)
	tappedBlack[5].Tapped = true

	price := func(pol *heuristic.Policy, pu *protocol.PurposeView, lands []protocol.CardView) float64 {
		return rankValue(t, pol, torrentInput(t, pu, lands), "Cast it")
	}
	bare := func(lands []protocol.CardView) float64 { return price(heuristic.New(), nil, lands) }
	plain := &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Reanimates: true}}}

	if with, returned := price(heuristic.New(), terms, black), price(heuristic.New(), plain, black); !nearly(with, returned) || nearly(with, bare(black)) {
		t.Errorf("black can pay: the cast is %.2f, a plain return %.2f, undeclared %.2f: want the Titan's return credited", with, returned, bare(black))
	}
	if with, undeclared := price(heuristic.New(), terms, red), bare(red); !nearly(with, undeclared) {
		t.Errorf("only red can pay: the cast is %.2f, undeclared %.2f: want no return credited", with, undeclared)
	}
	if with, undeclared := price(heuristic.New(), terms, tappedBlack), bare(tappedBlack); !nearly(with, undeclared) {
		t.Errorf("its one Swamp is tapped: the cast is %.2f, undeclared %.2f: want no return credited", with, undeclared)
	}
	if with, undeclared := price(off, terms, black), price(off, nil, black); !nearly(with, undeclared) {
		t.Errorf("switch off: the cast is %.2f, undeclared %.2f: want it read as undeclared, as before #8937", with, undeclared)
	}
}
