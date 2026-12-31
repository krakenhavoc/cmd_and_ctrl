package heuristic

import "fmt"

// doomed_memo.go — #10297: whether the bot is doomed at home, read once a
// state.
//
// doomedAtHome (home_worth.go, #7640) asks whether the last opponent's next
// swing kills the bot with every creature it has at home. Nothing in the
// question names the attack being priced: the home it reads is the whole
// board's, the declared attackers counted in. Yet swingHomeCost asks it for
// every swing the wide-swing search prices (attack_wide.go), and keepValue
// for every attack move (crack_back.go), and each ask matches the
// opponent's whole board against that home again (crackThrough). On seed
// 21102005's 163-permanent board (perf16; atraxa-superfriends / jund-landfall
// / group-hug / dimir-ninjas, turn 20), group-hug's pass at declare
// attackers took 2.2 s, and a quarter of it was these repeats.
//
// The memory hangs off crackMemoState, as homeKillers' does
// (clamp_host.go): it belongs to one state, is dropped when the board, the
// bot's seat or its life moves (crackMemoInputs) or when the attack offers
// are set again (noteAttackOffers), and a state with noBlock set remembers
// nothing. It is keyed besides by the policy, the opponents, whose turn and
// step it is, and the spare mana that decides which creature cards in hand
// count as home.
//
// A dry run's meter (equip_dry_run_cap.go) counts the block tests and
// matchings a read makes. While a meter is hung the read is made afresh, as
// before, so a metered run counts what it counted and the cap keeps the
// same runs: the memory changes when work is done, never what is decided.

// doomedMemoCheck makes every remembered answer read afresh too, and panics
// when the two differ. Tests turn it on.
var doomedMemoCheck = false

// doomedKey is what a doomedAtHome read depends on that crackMemoInputs
// does not name.
type doomedKey struct {
	p      *Policy
	opps   **SeatEval // &st.opps[0]
	nopps  int
	myTurn bool
	step   string
	spare  int
}

// doomedAtHome is doomedAtHomeNow, from st's memory when it holds it.
func (p *Policy) doomedAtHome(st *state) bool {
	if !p.cfg.DoomedKeepsNothing || st.myEval == nil || len(st.opps) == 0 {
		return p.doomedAtHomeNow(st)
	}
	// A metered state is not touched: crackMemo may make its memory afresh.
	if st.crackMemory != nil && st.crackMemory.work != nil {
		return p.doomedAtHomeNow(st)
	}
	m := st.crackMemo()
	if m == nil || m.work != nil {
		return p.doomedAtHomeNow(st)
	}
	key := doomedKey{p: p, opps: &st.opps[0], nopps: len(st.opps), myTurn: st.myTurn, step: st.step, spare: p.spareMana(st)}
	if got, ok := m.doomed[key]; ok {
		if doomedMemoCheck {
			if fresh := p.doomedAtHomeNow(st); fresh != got {
				panic(fmt.Sprintf("doomedAtHome: remembered %v, fresh %v", got, fresh))
			}
		}
		return got
	}
	got := p.doomedAtHomeNow(st)
	if m.doomed == nil {
		m.doomed = map[doomedKey]bool{}
	}
	m.doomed[key] = got
	return got
}
