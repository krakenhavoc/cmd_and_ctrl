package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_graveyard_cast_test.go is Config.ChargeIdleGraveyardCasts
// (idle_graveyard_cast.go, #8424): Dire Fleet Daredevil with no instant
// or sorcery in an opponent's graveyard is a 2/1 first striker, and its
// trigger is not priced as live (judged-6c41bead-485-s1).

func noIdleGraveyardCasts() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.ChargeIdleGraveyardCasts = false
	return heuristic.NewWithConfig(cfg)
}

const daredevilLabel = "Cast Dire Fleet Daredevil"

// idleDaredevilBoard is three lands, Dire Fleet Daredevil in hand, the
// commander flag and the graveyards given: mine is seat 0's, theirs seat
// 1's.
func idleDaredevilBoard(t *testing.T, commander bool, mine, theirs []protocol.CardView) castBoard {
	t.Helper()
	daredevil := creature(cardID(30), 0, "Dire Fleet Daredevil", 2, 1, func(c *protocol.CardView) {
		c.ManaCost = "{1}{R}"
		c.IsCommander = commander
		c.Abilities = []string{"first strike"}
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered",
			Label:   "Exile target instant or sorcery card from an opponent's graveyard; you may cast it this turn",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, CastsThisTurn: true}}}}}
	})
	v := newView([]protocol.PlayerView{newSeat(0, withHand(daredevil), withGraveyard(mine...)), newSeat(1, withGraveyard(theirs...)), newSeat(2), newSeat(3)},
		withBattlefield(swamps(3, 40)...), withTurn(9, 0, "precombat_main"))
	return castBoard{v: v, moves: []legal.Move{passMove(0), castMove(t, 0, daredevil.InstanceID, daredevilLabel)}}
}

func idleGraveCardOf(seat int, typeLine string) protocol.CardView {
	c := graveCard(typeLine)
	c.Owner, c.Controller = seatID(seat).String(), seatID(seat).String()
	return c
}

// The charge is taken only while no opponent's graveyard holds an
// instant or sorcery card, and never from a commander.
func TestTheIdleGraveyardCastChargeReadsTheGraveyards(t *testing.T) {
	for _, tc := range []struct {
		name         string
		commander    bool
		mine, theirs []protocol.CardView
		charged      bool
	}{
		{"all empty", false, nil, nil, true},
		{"a creature in theirs", false, nil, []protocol.CardView{idleGraveCardOf(1, "Creature — Elf")}, true},
		{"a sorcery only in mine", false, []protocol.CardView{idleGraveCardOf(0, "Sorcery")}, nil, true},
		{"an instant in theirs", false, nil, []protocol.CardView{idleGraveCardOf(1, "Instant")}, false},
		{"a commander, all empty", true, nil, nil, false},
	} {
		b := idleDaredevilBoard(t, tc.commander, tc.mine, tc.theirs)
		on, off := valueOf(t, heuristic.New(), b.v, 1, b.moves...), valueOf(t, noIdleGraveyardCasts(), b.v, 1, b.moves...)
		if charged := on < off-1e-9; charged != tc.charged {
			t.Errorf("%s: cast %.2f, %.2f with the switch off; want charged %v", tc.name, on, off, tc.charged)
		}
	}
}

// With nothing else to cast, the body is still worth the mana.
func TestAnIdleGraveyardCastIsStillCastAlone(t *testing.T) {
	b := idleDaredevilBoard(t, false, nil, nil)
	if got := chosen(t, heuristic.New(), b.v, b.moves...); got != daredevilLabel {
		t.Errorf("nothing else to cast: chose %q, want %q", got, daredevilLabel)
	}
}

func TestChargeIdleGraveyardCastsIsOffInTheBaseline(t *testing.T) {
	if !heuristic.DefaultConfig().ChargeIdleGraveyardCasts || heuristic.BaselineConfig().ChargeIdleGraveyardCasts {
		t.Error("want ChargeIdleGraveyardCasts on by default and off in the baseline")
	}
}
