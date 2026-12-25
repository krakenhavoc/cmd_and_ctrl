package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// untap_up_to.go is Config.UntapPicksSkipUntapped (#7627): a row that
// declares UntapsTargets, whose whole effect untaps its targets, does
// nothing to a pick that is already untapped.
//
// The rows are mostly planeswalker abilities whose targets are "up to N"
// (Tezzeret the Seeker's "+1: Untap up to two target artifacts", Tyvar,
// Jubilant Brawler's "+1: Untap up to one target creature", Teferi,
// Temporal Archmage's −1), so untap_permanents.go's rule, which prices a
// row whose every pick is untapped below passing, does not fit: the
// loyalty the activation adds is still worth having with no pick. Each
// pick of the bot's own added OwnPermanentTarget whatever its state, so
// an untapped Thought Vessel outranked a tapped Sol Ring, and two
// untapped picks outranked one tapped pick or none. bot68 and data69
// (#6980) counted 83 of 92 such activations that untapped only untapped
// permanents.
//
// Here the untapped picks are dropped before the targets are priced, so
// the row is priced as if it named only its tapped picks. A tapped pick
// then wins, and with nothing tapped every pick is priced as none. The
// declaration is on the card (#7519: no new text pattern).

// dropUntappedPicks drops the permanents among a row's targets that are
// untapped now when its purpose declares UntapsTargets. A player pick and
// a pick the view does not show are kept.
func (st *state) dropUntappedPicks(pv *protocol.PurposeView, targets []targetRef) []targetRef {
	if pv == nil || !pv.UntapsTargets {
		return targets
	}
	out := targets[:0:0]
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && !c.Tapped {
			continue
		}
		out = append(out, t)
	}
	return out
}
