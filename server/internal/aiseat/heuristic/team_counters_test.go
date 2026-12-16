package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_counters_test.go — #6595, round 6: Bristly Bill's counter
// doubling, and Blood Artist-style drains that see the opponents'
// creatures die.

func noEngines6() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceTeamCounters = false
	cfg.DeathsAnyCreature = false
	return heuristic.NewWithConfig(cfg)
}

// bristlyBill is Bristly Bill, Spine Sower with its doubling row.
func bristlyBill(id string, counters int) protocol.CardView {
	c := creature(id, 0, "Bristly Bill, Spine Sower", 2+counters, 2+counters)
	c.ManaCost = "{1}{G}"
	if counters > 0 {
		c.Counters = map[string]int{"+1/+1": counters}
	}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0,
		Label:    "{3}{G}{G}: Double the number of +1/+1 counters on each creature you control.",
		ManaCost: "{3}{G}{G}",
		Purpose:  &protocol.PurposeView{Answers: &[]string{"pump"}, DoublesTeamCounters: true},
	}}
	return c
}

// The logged window: Bristly Bill with three counters and a 4/4 Hydra
// with two, five lands open in the bot's main phase, a Gyre Sage in
// hand. The doubling adds five counters, and it was priced at the flat
// activation price below the Sage.
func TestBristlyBillDoublesTheTeamsCounters(t *testing.T) {
	hydra := creature(cardID(2), 0, "Hydra", 4, 4)
	hydra.Counters = map[string]int{"+1/+1": 2}
	sage := creature(cardID(5), 0, "Gyre Sage", 1, 2)
	sage.ManaCost = "{1}{G}"
	board := append(forests(5, 40), bristlyBill(cardID(1), 3), hydra)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(sage)), newSeat(1, withLife(40)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(5), "Cast Gyre Sage"),
		activateMove(t, 0, cardID(1), "Bristly Bill, Spine Sower: {3}{G}{G}: Double the number of +1/+1 counters on each creature you control.", nil)}
	with := valueOf(t, heuristic.New(), v, 2, moves...)
	sageV := valueOf(t, heuristic.New(), v, 1, moves...)
	without := valueOf(t, noEngines6(), v, 2, moves...)
	if with <= sageV {
		t.Errorf("the doubling of five counters scored %.2f, the Gyre Sage %.2f: want the doubling", with, sageV)
	}
	if with <= without {
		t.Errorf("the doubling scored %.2f, %.2f at the flat price: want more", with, without)
	}

	// With no counter to double it is worth less than passing.
	bare := append(forests(5, 40), bristlyBill(cardID(1), 0))
	v2 := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40))},
		withBattlefield(bare...), withTurn(9, 0, "precombat_main"))
	if got := valueOf(t, heuristic.New(), v2, 2, moves...); got >= 0 {
		t.Errorf("a doubling of no counters scored %.2f, want below passing", got)
	}
}

// Blood Artist sees every creature die. With the opponents' creatures on
// the battlefield its cast, and Sanguine Bond's, count their deaths too.
func TestBloodArtistCountsTheOpponentsDeaths(t *testing.T) {
	artist := drainer(cardID(2), 0, "Blood Artist", 0, 1)
	artist.AbilityRows[0].Purpose.DeathPayoffAnyCreature = true
	bond := spell(cardID(9), 0, "Sanguine Bond", "{3}{B}{B}")
	bond.TypeLine = "Enchantment"
	bond.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "target opponent loses that much",
		Purpose: &protocol.PurposeView{Fires: "life_gain", LoseLifeThatMuch: true}}}
	board := append(swamps(5, 40), creature(cardID(6), 0, "Bear", 2, 2),
		creature(cardID(20), 1, "Ogre", 3, 3), creature(cardID(21), 2, "Elf", 1, 1), creature(cardID(22), 2, "Wolf", 2, 2))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(artist, bond)), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(2), "Cast Blood Artist"), castMove(t, 0, cardID(9), "Cast Sanguine Bond")}
	if with, without := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noEngines6(), v, 1, moves...); with <= without {
		t.Errorf("Blood Artist scored %.2f with the opponents' deaths, %.2f without: want more", with, without)
	}
	// Sanguine Bond with Blood Artist on the battlefield.
	board2 := append(board, artist)
	v2 := newView([]protocol.PlayerView{newSeat(0, withHand(bond)), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(board2...), withTurn(9, 0, "precombat_main"))
	if with, without := valueOf(t, heuristic.New(), v2, 2, moves...), valueOf(t, noEngines6(), v2, 2, moves...); with <= without {
		t.Errorf("Sanguine Bond scored %.2f with the opponents' deaths, %.2f without: want more", with, without)
	}
	// A drain that sees only the bot's own creatures is unchanged.
	zul := drainer(cardID(3), 0, "Zulaport Cutthroat", 1, 0)
	v3 := newView([]protocol.PlayerView{newSeat(0, withHand(zul)), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	m3 := []legal.Move{passMove(0), castMove(t, 0, cardID(3), "Cast Zulaport Cutthroat")}
	if with, without := valueOf(t, heuristic.New(), v3, 1, m3...), valueOf(t, noEngines6(), v3, 1, m3...); with != without {
		t.Errorf("Zulaport Cutthroat scored %.2f, %.2f without: want the same", with, without)
	}
}
