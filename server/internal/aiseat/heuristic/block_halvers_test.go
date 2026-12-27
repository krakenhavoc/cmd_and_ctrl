package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_halvers_test.go: #7727's guard (Config.BlockReadsDamageSacrifices).
// The switches' own cases are in block_halvers_internal_test.go and on the
// judged window in suite/issue7727_test.go.

// The guard: the bot's own creature with the same static is not a
// free blocker. At 30 it does not block a 5/5, which would cost five of
// its permanents (or, as the bot reads it, the creature).
func TestOwnDralnuDoesNotBlockForFree(t *testing.T) {
	atk := creature(cardID(900), 1, "Craw Wurm", 5, 5)
	atk.Tapped = true
	atk.AttackingTarget = seatID(0).String()
	dralnu := creature(cardID(1), 0, "Dralnu, Lich Lord", 3, 3)
	dralnu.Purpose = &protocol.PurposeView{DamageSacrificesPermanents: true}
	cards := []protocol.CardView{atk, dralnu}
	for i := 0; i < 6; i++ {
		cards = append(cards, land(cardID(910+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1)},
		withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, dralnu.InstanceID, atk.InstanceID), finishBlocksMove(0))
	if strings.HasPrefix(chose(t, in, decideWith(t, in, nil)), "Block") {
		t.Fatal("the bot's own Dralnu chumped a 5/5 at 30")
	}
}
