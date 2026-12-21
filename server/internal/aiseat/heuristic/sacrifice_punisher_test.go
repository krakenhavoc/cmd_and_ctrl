package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_punisher_test.go pins #7023: a token the bot sacrifices under
// an opponent's Bloodroot Apothecary costs it two poison counters, and a
// tenth counter is refused.

func bloodrootApothecary(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Bloodroot Apothecary", 3, 3, keywords("toxic 2"))
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "That player gets two poison counters",
		Purpose: &protocol.PurposeView{Fires: "opponent_sacrifice", SacrificerPoison: 2, SacrificedNoncreatureToken: true}}}
	return c
}

func bloodToken(id string, controller int) protocol.CardView {
	c := artifact(id, controller, "Blood")
	c.TypeLine = "Token Artifact — Blood"
	c.IsToken = true
	c.ManaAbilities = nil
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "{1}, {T}, Sacrifice this artifact: Draw a card.",
		ManaCost: "{1}", TapCost: true, SacrificeSelf: true, Purpose: &protocol.PurposeView{Draws: 1}}}
	return c
}

func withPoison(n int) seatOpt { return func(p *protocol.PlayerView) { p.Poison = n } }

func noSacrificePunishers() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceSacrificePunishers = false
	return heuristic.NewWithConfig(cfg)
}

// TestNoBloodCrackedIntoTenthPoison is 54000 B turn 28: current1 at 34
// life and 8 poison cracked a Blood token under current3's Apothecary for
// a card and lost to the tenth counter, as the mana sink of its second
// main phase. It passes now; the back-out draws.
func TestNoBloodCrackedIntoTenthPoison(t *testing.T) {
	blood := bloodToken(cardID(5), 0)
	board := append(manaLands(2, 0, 90), blood, bloodrootApothecary(cardID(20), 1))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(34), withPoison(8)), newSeat(1)},
		withBattlefield(board...), withTurn(28, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, blood.InstanceID, "Blood: {1}, {T}, Sacrifice: Draw a card", &legal.MoveCost{Mana: "{1}"})}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("at 8 poison under the Apothecary the bot cracked the Blood (%s)", why)
	}
	if i, why := decideOn(t, noSacrificePunishers(), v, moves...); i != 1 {
		t.Errorf("back-out: the bot passed (%s); want the draw, as before", why)
	}
}

// TestTreasureCrackedForACastCostsPoison: a cast the lands pay is priced
// as without the Apothecary, one that needs the Treasure is charged its
// two counters, and at 8 poison it is refused.
func TestTreasureCrackedForACastCostsPoison(t *testing.T) {
	d := drawTwo(cardID(1))
	moves := []legal.Move{passMove(0), castMove(t, 0, d.InstanceID, "Cast Divination")}
	moves[1].Cost = &legal.MoveCost{Mana: "{2}{U}"}
	price := func(lands, poison int, opp protocol.CardView) float64 {
		board := append(manaLands(lands, 0, 90), treasure(cardID(6), 0), opp)
		v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withPoison(poison), withHand(d)), newSeat(1)},
			withBattlefield(board...), withTurn(8, 0, "precombat_main"))
		return rankValue(t, heuristic.New(), input(0, v, moves...), "Cast Divination")
	}
	bear := creature(cardID(20), 1, "Bear", 3, 3)
	apo := bloodrootApothecary(cardID(20), 1)
	if with, without := price(3, 0, apo), price(3, 0, bear); with != without {
		t.Errorf("lands pay it: under the Apothecary %g, without %g; want equal", with, without)
	}
	if with, without := price(2, 0, apo), price(2, 0, bear); !(with < without) {
		t.Errorf("the Treasure pays: under the Apothecary %g, without %g; want it cheaper without", with, without)
	}
	if with := price(2, 8, apo); with > -1000 {
		t.Errorf("at 8 poison the Treasure's two counters are the tenth: %g, want refused", with)
	}
	if mine := price(2, 8, bloodrootApothecary(cardID(20), 0)); mine < 0 {
		t.Errorf("under my own Apothecary %g: only an opponent's punishes", mine)
	}
}
