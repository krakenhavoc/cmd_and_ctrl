package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// partner_picks.go is #7098's Config.PricePartnerTutorPicks: the
// enters trigger of partner with [name] (CR 702.124j), "target player
// may put [name] into their hand from their library, then shuffle",
// whose target the catalog declares neither Beneficial nor Harmful.
// Without a declaration the player pick fell through to the removal
// price and went to an opponent, who has no copy of the partner to
// find (judged18: Cazur, Kamber and Laurine, 20 of 20 picks). Priced
// as a Beneficial pick (beneficial_pick.go), the bot targets itself.

// partnerWithKeyMark is the mark the catalog's partner with row puts in
// its trigger key (effects.PartnerWithKeyMark), which the prompt's
// shared target key carries.
const partnerWithKeyMark = " — partner with "

// partnerTutorPick reports whether ch is the player pick of a partner
// with trigger that the engine declares neither way.
func (st *state) partnerTutorPick(cfg Config, ch *protocol.PendingChoiceView) bool {
	if !cfg.PricePartnerTutorPicks || ch == nil || ch.PickTarget == nil {
		return false
	}
	pt := ch.PickTarget
	if pt.Beneficial || pt.Harmful || pt.ChosenFor != "" || len(pt.Players) == 0 || len(pt.Cards) > 0 {
		return false
	}
	return strings.Contains(ch.SharedTargetKey, partnerWithKeyMark)
}
