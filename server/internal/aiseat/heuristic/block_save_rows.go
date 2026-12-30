package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_save_rows.go — data159: freeSaveCost's free save rows, found
// once a state.
//
// A block's kill asks freeSaveCost (block_saves.go, #6701) for each
// attacker it prices, and the attack planner's dry runs price every
// attacker against every blocker, so each call scanned the whole
// battlefield for the attacker's controller's rows. On a 317-permanent
// board (data159, seed 15903006, turn 19, the selesnya-tokens seat's 290
// creatures attacking) that scan was 36 s of two 33 s declare-attackers
// windows, for a board with no free save row at all. Which rows are
// free saves depends on the board, never on the attacker, so they are
// found once and kept by controller.
//
// The state is changed in place in places, and a copy of the state
// shares the pointer, so the rows answer only while what they were
// found under is unchanged: the owning state, the view and its
// battlefield, and st.bf by identity and size.

// freeSaveRowsMemo is one state's free save rows, by controller.
type freeSaveRowsMemo struct {
	in   freeSaveRowsInputs
	rows map[string][]freeSaveAt
}

// freeSaveAt is one free save row and the permanent it is on.
type freeSaveAt struct {
	src *protocol.CardView
	row *protocol.ActivatedAbilityView
}

type freeSaveRowsInputs struct {
	owner  *state
	view   *protocol.GameView
	cards  *protocol.CardView // &view.Battlefield.Cards[0]
	ncards int
	bf     mapID
}

// freeSaveRows is every free save row (freeSaveRow) on a permanent of
// ctrl's that the engine implements.
func (st *state) freeSaveRows(ctrl string) []freeSaveAt {
	k := freeSaveRowsInputs{owner: st, view: st.view, bf: idOf(st.bf)}
	if st.view != nil {
		if n := len(st.view.Battlefield.Cards); n > 0 {
			k.cards, k.ncards = &st.view.Battlefield.Cards[0], n
		}
	}
	m := st.freeSaves
	if m == nil || m.in != k {
		m = &freeSaveRowsMemo{in: k, rows: map[string][]freeSaveAt{}}
		for _, c := range st.bfCards() {
			if c.Unimplemented {
				continue
			}
			for i := range c.ActivatedAbilities {
				if r := &c.ActivatedAbilities[i]; freeSaveRow(c, r) {
					m.rows[c.Controller] = append(m.rows[c.Controller], freeSaveAt{src: c, row: r})
				}
			}
		}
		st.freeSaves = m
	}
	return m.rows[ctrl]
}
