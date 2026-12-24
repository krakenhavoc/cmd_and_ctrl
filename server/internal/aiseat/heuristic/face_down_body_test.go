package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// face_down_body_test.go — #7916: a row that manifests under its
// controller declares the face-down 2/2 it puts down (Purpose.FaceDown).

const masteryLabel = "Mastery of the Unseen: {3}{W}: Manifest the top card of your library."

// masteryOfTheUnseen is the enchantment with its manifest row as the
// catalog declares it, faceDown 0 for the row as it was before #7916.
func masteryOfTheUnseen(id string, faceDown int) protocol.CardView {
	return enchantment(id, 0, "Mastery of the Unseen", "{1}{W}", func(c *protocol.CardView) {
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0,
			Label: "{3}{W}: Manifest the top card of your library.", ManaCost: "{3}{W}",
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, FaceDown: faceDown},
		}}
	})
}

func noFaceDownBodies() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceFaceDownBodies = false
	return heuristic.NewWithConfig(cfg)
}

// The logged window (data72, seed 7272102, seat 1, T7): the bot's own
// end step, four mana open, nothing else to spend it on. The manifest
// priced the flat +0.50 and the bot passed in all 59 of the game's
// offers; a 2/2 for spare mana is worth taking.
func TestMasteryOfTheUnseenManifestsWithSpareMana(t *testing.T) {
	board := append(plainsRow(4), masteryOfTheUnseen(cardID(1), 1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(7, 0, "end"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, cardID(1), masteryLabel, nil)}
	if got := chosen(t, heuristic.New(), v, moves...); got != masteryLabel {
		t.Errorf("chose %q, want the manifest", got)
	}
	if got := chosen(t, noFaceDownBodies(), v, moves...); got == masteryLabel {
		t.Errorf("with PriceFaceDownBodies off it chose the manifest: want the pass it made before #7916")
	}
	with, without := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noFaceDownBodies(), v, 1, moves...)
	if with <= without {
		t.Errorf("the manifest scored %.2f, %.2f with the switch off: want more", with, without)
	}
}

// With the switch off the declared row is priced exactly as the
// undeclared one was.
func TestFaceDownBodyOffKeepsTheFlatPrice(t *testing.T) {
	v := func(faceDown int) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40))},
			withBattlefield(append(plainsRow(4), masteryOfTheUnseen(cardID(1), faceDown))...), withTurn(7, 0, "end"))
	}
	moves := []legal.Move{passMove(0), activateMove(t, 0, cardID(1), masteryLabel, nil)}
	if off, before := valueOf(t, noFaceDownBodies(), v(1), 1, moves...), valueOf(t, heuristic.New(), v(0), 1, moves...); off != before {
		t.Errorf("declared with the switch off scored %.2f, undeclared %.2f: want the same", off, before)
	}
}
