package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_kills_memo.go — #9997: the spare-blocker check's kills, read once
// for each set of blockers.
//
// answeredKillers asks needsSpare (crack_spare.go, #8700) of every home
// the attack planner prices: the home with everyone in it, and the home
// with each attacker gone (keepValue, crack_focus.go). needsSpare then
// asks whether the swing kills the bot through that home less each of its
// blockers in turn. So a home of n blockers was read n times over, and
// across the n homes with one attacker gone each home less two blockers
// was read twice, once in each order. In #9997's window (Bello's 34
// permanents) these reads were a seventh of every equip move's attack
// dry run.
//
// crackKills reads home only through crackBackPower, whose answer is the
// same whichever of two equal blockers it holds and in whatever order
// (tap_keep_memo.go, #9254). So a read is remembered by how many of each
// kind of blocker there are, beside tapKeepMemo's own reads, on the same
// state and dropped with them (crackMemoInputs). The swing it is read
// against is the opponent's crack-back attackers as grownAttackers has
// them, which the state and the policy settle; the key names the
// opponent, the policy, the opponents and whose turn it is, as
// tapKeepKey does.

// spareKillsMemoCheck makes every remembered read price afresh too, and
// panics when the two differ. Tests turn it on.
var spareKillsMemoCheck = false

// spareKillsKey is one remembered read: tapKeepKey's fields with the
// opponent whose swing it is in skip's place.
type spareKillsKey struct {
	tapKeepKey
	seat string
}

// needsSpareKept is needsSpare of seat's crack-back attackers (theirs, as
// grownAttackers grows them), with its reads from st's memory when it
// holds them.
func (p *Policy) needsSpareKept(st *state, seat string, theirs, home []*protocol.CardView) bool {
	grown := p.grownAttackers(st, seat, theirs)
	m := st.crackMemo()
	if m == nil || len(st.opps) == 0 {
		return st.needsSpare(grown, home)
	}
	k := m.tapKeepMemory()
	return st.needsSpareBy(grown, home, func(home []*protocol.CardView) bool {
		key := spareKillsKey{tapKeepKey: tapKeepKey{p: p, opps: &st.opps[0], nopps: len(st.opps), myTurn: st.myTurn, blockers: k.count(st, home)}, seat: seat}
		if kills, ok := k.spareKills[key]; ok {
			if spareKillsMemoCheck {
				if fresh := st.crackKills(grown, home); fresh != kills {
					panic(fmt.Sprintf("needsSpareKept: remembered %v, fresh %v", kills, fresh))
				}
			}
			return kills
		}
		kills := st.crackKills(grown, home)
		if k.spareKills == nil {
			k.spareKills = map[spareKillsKey]bool{}
		}
		k.spareKills[key] = kills
		return kills
	})
}
