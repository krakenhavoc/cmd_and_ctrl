package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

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
//
// Config.UntapRowsNeedEffect adds the rows that also declare
// UntapGrowsArtifactCreature. Tezzeret, Cruel Captain's "0: Untap target
// artifact or creature. If it's an artifact creature, put a +1/+1 counter
// on it." names one pick and adds no loyalty, so priced as none it kept
// the flat activation price: data69 (#6980) saw it untap an untapped,
// non-artifact Atraxa in 37 of 40 activations, once over its own −3
// tutor at the same price. An untapped artifact creature keeps its pick,
// since it gains the counter. When every pick the move names is dropped
// and the row adds no loyalty, the activation does nothing at all, and it
// is priced below passing.

// untapRowPicks applies UntapPicksSkipUntapped and UntapRowsNeedEffect to
// one activation m's targets. idle reports a move that named picks, lost
// them all, and adds no loyalty: it does nothing.
func (st *state) untapRowPicks(cfg Config, m legal.Move, pv *protocol.PurposeView, targets []targetRef) (out []targetRef, idle bool) {
	if pv != nil && pv.UntapGrowsArtifactCreature && !cfg.UntapRowsNeedEffect {
		return targets, false
	}
	out = st.dropUntappedPicks(pv, targets)
	if !cfg.UntapRowsNeedEffect || len(targets) == 0 || len(out) > 0 {
		return out, false
	}
	return out, m.Cost == nil || m.Cost.Loyalty <= 0
}

// dropUntappedPicks drops the permanents among a row's targets that are
// untapped now when its purpose declares UntapsTargets. A player pick and
// a pick the view does not show are kept.
func (st *state) dropUntappedPicks(pv *protocol.PurposeView, targets []targetRef) []targetRef {
	if pv == nil || !pv.UntapsTargets {
		return targets
	}
	out := targets[:0:0]
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && !c.Tapped && !(pv.UntapGrowsArtifactCreature && artifactCreature(c)) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// artifactCreature reports whether c is an artifact creature now.
func artifactCreature(c *protocol.CardView) bool { return isArtifact(c) && isCreature(c) }
