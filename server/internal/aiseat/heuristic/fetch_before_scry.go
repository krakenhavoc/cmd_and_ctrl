package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_before_scry.go is Config.FetchBeforeOwnScry (trig134): a fetch
// land the bot will crack anyway is cracked in response to its own scry or
// surveil, so the shuffle comes before the look and not after it.
//
// The trig134 audit played Temple of Mystery beside an untapped Polluted
// Delta. With the Temple's "scry 1" on the stack the bot passed ("nothing
// worth doing"), scried, and cracked the Delta later in the turn: the
// search shuffled the library and the scry was lost. A fetch otherwise
// waits for the end step before the bot's turn (activation_wait.go), which
// shuffles away a scry taken on the bot's own turn all the same. Cracked
// in response, the fetch resolves first (CR 405.5: the last item put on
// the stack resolves first), the library is shuffled, and the scry then
// sets up the new top. A landfall payoff on the battlefield sees its
// second land either way.
//
// So, with the switch on, a fetch clears PassThreshold when:
//
//   - it is an activation of the bot's own land that sacrifices it for
//     lands (activation_wait.go's fetchRow), costs no mana and names no
//     target;
//   - an item the bot controls on the stack scries or surveils, read as
//     the trigger-order rules read one (TriggerTraits.Filters), and the
//     fetch's own activation is not that item;
//   - no landfall payoff waits in hand or the command zone, which keeps
//     the fetch for its trigger (fetch_for_draw.go keeps it the same way).
//
// The fetch is priced as before; only its bar moves.

// fetchBeforeOwnScry reports whether m is a fetch that should resolve
// before the bot's own scry or surveil on the stack.
func (p *Policy) fetchBeforeOwnScry(st *state, m legal.Move) bool {
	if m.Kind != legal.KindActivate {
		return false
	}
	if c := m.Cost; c != nil && c.Mana != "" {
		return false
	}
	ap := decode[activateParams](m.Params)
	if len(ap.Targets) > 0 {
		return false
	}
	src := st.bf[ap.SourceCardID]
	return p.fetchRowBeforeOwnScry(st, src, rowAt(src, ap.AbilityIndex))
}

// fetchRowBeforeOwnScry is fetchBeforeOwnScry for a source and its row;
// answers.go's valueWaits asks it too, so the fetch keeps its price while
// the scry is on the stack instead of waiting for it.
func (p *Policy) fetchRowBeforeOwnScry(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if !p.cfg.FetchBeforeOwnScry || st.seat == nil || len(st.view.StackItems) == 0 ||
		src == nil || row == nil || row.Purpose == nil || row.ManaCost != "" {
		return false
	}
	var ps purposeSet
	ps.add(row.Purpose)
	if !st.fetchRow(src, row, ps) {
		return false
	}
	for _, zone := range [][]protocol.CardView{st.seat.Hand.Cards, st.seat.Command.Cards} {
		for k := range zone {
			if hasLandfallRow(&zone[k]) || landfallExtraTriggers(&zone[k]) > 0 {
				return false
			}
		}
	}
	return st.ownScryOnStack()
}

// ownScryOnStack reports whether an item the bot controls on the stack
// scries or surveils its library.
func (st *state) ownScryOnStack() bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			continue
		}
		if t := protocol.TriggerTraitsOf(it, nil); t.Filters && !shufflesOwnLibrary(it) {
			return true
		}
	}
	return false
}

// shufflesOwnLibrary reports whether the item itself shuffles (a search
// that then scries looks at the shuffled library already).
func shufflesOwnLibrary(it *protocol.StackItemView) bool {
	return strings.Contains(strings.ToLower(it.Label+" "+it.AbilityText), "shuffle")
}
