package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_mill.go is #7175's Config.MillsKeepLibrary: an optional mill of
// the bot's own library is refused when it would leave the library under
// the floor a mill cost already keeps (mill_cost.go, libraryFloorOr).
//
// Two mills reached the bot unpriced:
//   - a "you may mill" confirm (Cemetery Tampering's upkeep, Barrowgoyf,
//     Shard of Broken Glass) was answered by the generic "take the offer";
//   - an activated row whose effect mills its controller (Skola
//     Grovedancer's "{2}{G}: Mill a card.") was a mana sink at +0.20 to
//     +0.50 whatever the library held.
//
// In 154201 dsc-death-toll said yes to Cemetery Tampering at a 3-card
// library, milled 7 times with the Grovedancer from about 20 cards, and
// lost to an empty draw at 31 life. The prompt now carries the count
// (PendingChoiceView.AcceptMills) and the row declares it
// (Purpose.SelfMills).

// selfMillShort reports whether milling n cards off the bot's own library
// would leave it under the floor.
func (p *Policy) selfMillShort(st *state, n int) bool {
	if !p.cfg.MillsKeepLibrary || n <= 0 || st.seat == nil || st.seat.Library.Kind != "library" {
		return false
	}
	return st.seat.Library.Count-n < p.libraryFloorOr(st, p.cfg.DredgeLibraryFloor)
}

// mayMillAnswer answers a "you may mill" confirm that would leave the
// library under the floor: decline. ok is false when it has nothing to
// say.
func (p *Policy) mayMillAnswer(st *state, ch *protocol.PendingChoiceView, yes bool) (float64, string, bool) {
	if ch == nil || ch.AcceptMills <= 0 || ch.Chooser != st.me || !p.selfMillShort(st, ch.AcceptMills) {
		return 0, "", false
	}
	why := fmt.Sprintf("may mill: %d cards would leave the library too short (#7175)", ch.AcceptMills)
	if yes {
		return 0.25, why, true
	}
	return 1, why, true
}

// activationSelfMills is the cards activation m's row declares it mills
// from its controller's library.
func (st *state) activationSelfMills(m legal.Move) int {
	if m.Kind != legal.KindActivate {
		return 0
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return 0
	}
	for i := range src.ActivatedAbilities {
		row := &src.ActivatedAbilities[i]
		if row.Index == cp.AbilityIndex && row.Purpose != nil {
			return row.Purpose.SelfMills
		}
	}
	return 0
}
