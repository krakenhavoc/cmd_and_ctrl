package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// demonstrate_pick.go is Config.PriceDemonstrateOpponent (#8423): the
// opponent demonstrate's copy goes to (CR 702.144a).
//
// Demonstrate asks two questions: "copy this spell?" and then "choose an
// opponent to also copy the spell". The second is an option_pick whose
// options are the opponents, and it declares no control_purpose, so no
// reader priced it: every opponent scored the same and the copy went to
// the first offered. In data104's Planechase seed 10410201 (the plane
// Strixhaven gives every instant and sorcery demonstrate), round 8,
// lcc-blood-rites's Fumigate copy went to seat 2 (30 life, Strength
// 16.6), offered first, with seat 3 (2 life, 4.8) the weakest.
//
// A copy is a spell the opponent casts for free, so it is a gift: with
// the switch on it goes to the weakest opponent by SeatEval.Strength, as
// entryControllerValue gives an entry_controller "benefit" (ADR 0102,
// owner decision 6). Elda, Conjurer of Spectacle, Silverquill Lecturer
// and the demonstrate cards (Excavation Technique, Healing Technique,
// Creative Technique and the rest) share the one question. A prompt
// whose options name no player keeps the enumerator's first answer. Off
// (the baseline and the arena's `heuristic-without:PriceDemonstrateOpponent`)
// every opponent scores the same.

// demonstrateQuestion is the shared question of the opponent pick.
const demonstrateQuestion = "Demonstrate — choose an opponent to also copy the spell"

// demonstrateOpponentValue scores one opponent of demonstrate's pick. The
// last return is false when the prompt is not that pick.
func (p *Policy) demonstrateOpponentValue(st *state, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !p.cfg.PriceDemonstrateOpponent || ch == nil || index == nil || ch.Reason != demonstrateQuestion {
		return 0, "", false
	}
	i := *index
	if i < 0 || i >= len(ch.PickOptions) || ch.PickOptions[i].Player == "" {
		return 0, "", false
	}
	opt := ch.PickOptions[i]
	// The enumerator's order breaks every tie.
	tie := -float64(i) / 1000
	e := st.evals[opt.Player]
	if e == nil {
		// A seat the view has no evaluation for: below every live one.
		return tie - 1000, "demonstrate: " + opt.Label, true
	}
	return -e.Strength + tie, "demonstrate: the copy to the weakest opponent (" + opt.Label + ")", true
}
