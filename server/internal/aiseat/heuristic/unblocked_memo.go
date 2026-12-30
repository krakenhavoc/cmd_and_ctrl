package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// unblocked_memo.go — #10267: one board's unblockedPower answers, made once.
//
// The two-turn race asks unblockedPower about the same swing against the
// same blockers many times over one board. fragileNext (race_spare_reserve.go)
// asks it once for each survivor left out, and its survivors are every
// creature of mine not blocked to death, so the race's prefixes, its two
// passes and its answers ask the same sets again and again. On seed
// 18010002's superfriends board (round 18) that was most of a 27 s
// decision: a trample bound's weighted matching for every ask.
//
// The memory hangs off crackMemoState (crack_answered.go), so it belongs to
// one state and is dropped with it: when another state asks, when the view
// or the seat is swapped, or when noBlock is set. An answer is kept only
// when every card asked about is a card of the state's own battlefield,
// which nothing writes to once the view is built; an ask naming a copy (a
// pumped attacker, a board an exchange left) is asked afresh. The key is the
// defender and the cards' places on the battlefield, in the order asked.
// unblockedPower reads nothing else that moves within one state, so the
// answer is the one asked afresh would give.

// unblockedMemo is one state's unblockedPower answers.
type unblockedMemo struct {
	firstStrikeTeam bool
	at              map[*protocol.CardView]uint16
	answers         map[string]int
}

// unblockedMemo is unblockedPower from st's memory when it may hold it.
func (st *state) unblockedMemo(defender string, attackers, blockers []*protocol.CardView) int {
	m, cm := st.unblockedMemoryOf()
	if m == nil {
		return unblockedPowerNow(st, defender, attackers, blockers)
	}
	key := make([]byte, 0, len(defender)+2*(len(attackers)+len(blockers))+1)
	key = append(key, defender...)
	for _, cards := range [2][]*protocol.CardView{attackers, blockers} {
		key = append(key, 0xff, 0xff)
		for _, c := range cards {
			i, ok := m.at[c]
			if !ok {
				return unblockedPowerNow(st, defender, attackers, blockers)
			}
			key = append(key, byte(i>>8), byte(i))
		}
	}
	if v, ok := m.answers[string(key)]; ok {
		return v
	}
	cm.tick(attackers, blockers)
	v := unblockedPowerNow(st, defender, attackers, blockers)
	m.answers[string(key)] = v
	return v
}

// unblockedMemory is st's unblockedMemo, nil when st must not remember.
func (st *state) unblockedMemory() *unblockedMemo {
	m, _ := st.unblockedMemoryOf()
	return m
}

// unblockedMemoryOf is unblockedMemory and the crackMemoState it hangs off.
func (st *state) unblockedMemoryOf() (*unblockedMemo, *crackMemoState) {
	if st == nil {
		return nil, nil
	}
	cm := st.crackMemo()
	if cm == nil {
		return nil, nil
	}
	if m := cm.unblocked; m != nil && m.firstStrikeTeam == st.firstStrikeTeam {
		return m, cm
	}
	cards := st.view.Battlefield.Cards
	if len(cards) == 0 || len(cards) >= 0xffff {
		return nil, nil
	}
	m := &unblockedMemo{
		firstStrikeTeam: st.firstStrikeTeam,
		at:              make(map[*protocol.CardView]uint16, len(cards)),
		answers:         map[string]int{},
	}
	for i := range cards {
		m.at[&cards[i]] = uint16(i)
	}
	cm.unblocked = m
	return m, cm
}

// tick counts one estimate made afresh, of attackers against blockers, on
// m's meter when it has one (equip_dry_run_cap.go): unblockedMemo's and
// raceEntry's, lethalCombatWith's matchings and couldBlockNow's block
// tests (#10287), and wideValueNow's swings (#10297). An estimate weighs
// one more than its attackers times its blockers, the pairs its matchings
// look at.
func (m *crackMemoState) tick(attackers, blockers []*protocol.CardView) {
	if m != nil && m.work != nil {
		*m.work += 1 + len(attackers)*len(blockers)
	}
}
