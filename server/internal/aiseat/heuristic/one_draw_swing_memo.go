package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// one_draw_swing_memo.go — data159: oneDrawLethalFloor's swing with
// nothing gone, worked out once a state and seat.
//
// The runner's ManaKeep prices each held removal spell at each target
// (heldRemovalPrice → cardTargetValue → threatRemovalValue), and every
// opposing creature it prices asks oneDrawLethalFloor, which grew and
// matched that creature's whole team twice: once with it and once
// without. On a 317-permanent board (data159, seed 15903006, turn 19,
// the selesnya-tokens seat's 290 creatures) that was 78 s of a 280 s
// game. The swing with nothing gone is the same for every creature of
// one seat, so it is kept per seat. The swing without the creature is
// asked only once the swing with it leaves the bot within a card's
// reach, which it rarely does.
//
// The state is changed in place in places, and a copy of the state
// shares the pointer, so a kept swing answers only while what it read is
// unchanged (oneDrawSwingInputs): the owning state, the view and its
// battlefield, and the block fields a pricer sets in place.

// oneDrawSwingMemo is one state's oneDrawWith answers, by seat.
type oneDrawSwingMemo struct {
	in    oneDrawSwingInputs
	seats map[string][2]int
}

// oneDrawSwingInputs is what a swing reads that can change under one
// state.
type oneDrawSwingInputs struct {
	owner        *state
	view         *protocol.GameView
	cards        *protocol.CardView // &view.Battlefield.Cards[0]
	ncards       int
	noBlock      mapID
	pairs        *pairTable
	crackGrowth  bool
	menaceBlocks bool
}

func (st *state) oneDrawSwingKey() oneDrawSwingInputs {
	k := oneDrawSwingInputs{
		owner: st, view: st.view, noBlock: idOf(st.noBlock), pairs: st.pairs,
		crackGrowth: st.crackGrowth, menaceBlocks: st.menaceBlocks,
	}
	if st.view != nil {
		if n := len(st.view.Battlefield.Cards); n > 0 {
			k.cards, k.ncards = &st.view.Battlefield.Cards[0], n
		}
	}
	return k
}

// oneDrawWith is oneDrawSwing's with and attackers: opposing seat's
// next all-in swing at the bot with nothing gone, kept per seat.
func (st *state) oneDrawWith(seat string) (with, attackers int) {
	k := st.oneDrawSwingKey()
	m := st.oneDrawSwings
	if m == nil || m.in != k {
		m = &oneDrawSwingMemo{in: k, seats: map[string][2]int{}}
		st.oneDrawSwings = m
	}
	if v, ok := m.seats[seat]; ok {
		return v[0], v[1]
	}
	theirs, _, mine := st.oneDrawSides(seat, nil)
	if len(theirs) > 0 {
		theirs = st.grownTeam(seat, theirs)
		theirs = append(theirs, st.attackTokensOf(seat, st.me)...)
		with, attackers = crackBackPower(st, theirs, mine), len(theirs)
	}
	m.seats[seat] = [2]int{with, attackers}
	return with, attackers
}
