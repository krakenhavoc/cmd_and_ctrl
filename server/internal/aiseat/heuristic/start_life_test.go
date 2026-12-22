package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// start_life_test.go pins #7192: Config.ScaleLifeToStart. The chump bar
// (BlockChumpLife) and the danger curve (Weights.DangerLife) are shares
// of the table's starting life, so a 20-life duel uses 4 and 5 and a
// 40-life Commander table keeps 8 and 10.

// firebrandBoard is duel1's gr-gr 200111 T5 cut down: the bot on life
// with Fanatical Firebrand (1/1); Goblin Boarders (3/2) and a 4/4 attack
// it for 7. Each chump and "no blocks" are offered.
func firebrandBoard(t *testing.T, life, start int) (aiseat.Input, string) {
	t.Helper()
	boarders := creature(cardID(900), 1, "Goblin Boarders", 3, 2, tapped(), attacking(0))
	raider := creature(cardID(901), 1, "Gorehorn Raider", 4, 4, tapped(), attacking(0))
	fb := creature(cardID(1), 0, "Fanatical Firebrand", 1, 1)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(start), withHandCount(2))},
		withBattlefield(boarders, raider, fb), withTurn(9, 1, "declare_blockers"))
	v.Settings = &protocol.TableSettingsView{StartingLife: start, CommanderDamage: 21}
	return input(0, v,
		blockMove(t, 0, fb.InstanceID, boarders.InstanceID),
		blockMove(t, 0, fb.InstanceID, raider.InstanceID),
		finishBlocksMove(0)), fb.InstanceID
}

func chumped(in aiseat.Input, d aiseat.Decision, blocker string) bool {
	return strings.Contains(string(in.Moves[d.Index].Params), blocker)
}

func TestDuelOnTwelveDoesNotChumpSeven(t *testing.T) {
	in, fb := firebrandBoard(t, 12, 20)
	if d := decideWith(t, in, nil); chumped(in, d, fb) {
		t.Fatalf("20-life duel on 12 facing 7: chose %s (%s); want no chump (5 left is above 4)", in.Moves[d.Index].Label, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.ScaleLifeToStart = false })
	if !chumped(in, off, fb) {
		t.Fatalf("switch off: chose %s (%s); want the old chump (5 left is under 8)", in.Moves[off.Index].Label, off.Reason)
	}
}

func TestDuelOnEightStillChumpsSeven(t *testing.T) {
	in, fb := firebrandBoard(t, 8, 20)
	if d := decideWith(t, in, nil); !chumped(in, d, fb) {
		t.Fatalf("20-life duel on 8 facing 7: chose %s (%s); want the chump", in.Moves[d.Index].Label, d.Reason)
	}
}

func TestCommanderLifeKeepsTheChumpBar(t *testing.T) {
	in, fb := firebrandBoard(t, 12, 40)
	on := decideWith(t, in, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.ScaleLifeToStart = false })
	if on.Index != off.Index || !chumped(in, on, fb) {
		t.Fatalf("40-life table on 12 facing 7: on %s, off %s; want the same chump both ways", in.Moves[on.Index].Label, in.Moves[off.Index].Label)
	}
}
