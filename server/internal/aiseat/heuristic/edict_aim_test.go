package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_aim_test.go is #7629's Config.AimEdictsByLoss: an edict trigger's
// player pick goes where it takes the most.

func noEdictPicks() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.AimEdictsByLoss = false
	return heuristic.NewWithConfig(cfg)
}

func edictTrigger(t *testing.T, label string, board ...protocol.CardView) protocol.GameView {
	t.Helper()
	board = append(board, creature(cardID(2), 0, "Shrike Harpy", 2, 2))
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(board...), withTurn(7, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(2), Reason: "target opponent",
			SharedTargetKey: "x|triggered|0|Shrike Harpy — " + label + "|step0", PickTarget: &protocol.LegalTargetsView{}}))
}

// The shape of judged-d611acb5-1439-s1: one opponent has only their
// commander, the leader has a token to feed the edict.
func TestEdictTakesTheLoneCommander(t *testing.T) {
	for _, label := range []string{"target opponent sacrifices a creature", "target opponent sacrifices a creature of their choice"} {
		v := edictTrigger(t, label,
			creature(cardID(10), 1, "Bello, Bard of the Brambles", 3, 3, commander()),
			creature(cardID(20), 2, "Ghalta", 12, 12), asToken(creature(cardID(21), 2, "Vampire", 1, 1)))
		moves := playerPickMoves(t, 1, 2)
		if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
			t.Errorf("%q: picked %d (%s), want the lone commander's player", label, i, why)
		}
		if i, why := decideOn(t, noEdictPicks(), v, moves...); i != 1 {
			t.Errorf("%q: with the switch off picked %d (%s); the test no longer shows the difference", label, i, why)
		}
	}
}

// A lone token is no better a victim than the leader's lone giant.
func TestEdictStillTakesTheLeadersLoneThreat(t *testing.T) {
	v := edictTrigger(t, "target opponent sacrifices a creature",
		asToken(creature(cardID(10), 1, "Vampire", 1, 1)), creature(cardID(20), 2, "Ghalta", 12, 12))
	if i, why := decideOn(t, heuristic.New(), v, playerPickMoves(t, 1, 2)...); i != 1 {
		t.Errorf("picked %d (%s), want the leader's only creature", i, why)
	}
}

// A clause that is not read keeps the usual price, at the leader.
func TestUnreadEdictKeepsItsPrice(t *testing.T) {
	v := edictTrigger(t, "target opponent sacrifices half the nonland permanents they control",
		creature(cardID(10), 1, "Bello, Bard of the Brambles", 3, 3, commander()),
		creature(cardID(20), 2, "Ghalta", 12, 12), asToken(creature(cardID(21), 2, "Vampire", 1, 1)))
	if i, why := decideOn(t, heuristic.New(), v, playerPickMoves(t, 1, 2)...); i != 1 {
		t.Errorf("picked %d (%s), want the usual pick", i, why)
	}
}

// Archon of Cruelty's label names no kind of permanent: its row declares
// the edict (TargetPurpose.Sacrifices, Config.PriceEdictEntries).
func TestDeclaredEdictTakesTheLoneCommander(t *testing.T) {
	v := edictTrigger(t, "target opponent sacrifices, discards, loses 3; you draw, gain 3",
		creature(cardID(10), 1, "Bello, Bard of the Brambles", 3, 3, commander()),
		creature(cardID(20), 2, "Ghalta", 12, 12), asToken(creature(cardID(21), 2, "Vampire", 1, 1)))
	entry := []protocol.TargetPurposeView{{Sacrifices: "creature or planeswalker", Discards: 1, LifeLoss: 3}}
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.InstanceID == cardID(2) {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever this creature enters or attacks", Purpose: &protocol.PurposeView{Targets: &entry}}}
		}
	}
	if i, why := decideOn(t, heuristic.New(), v, playerPickMoves(t, 1, 2)...); i != 0 {
		t.Errorf("picked %d (%s), want the lone commander's player", i, why)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceEdictEntries = false })
	if i, why := decideOn(t, off, v, playerPickMoves(t, 1, 2)...); i != 1 {
		t.Errorf("with the switch off picked %d (%s); the test no longer shows the difference", i, why)
	}
}
