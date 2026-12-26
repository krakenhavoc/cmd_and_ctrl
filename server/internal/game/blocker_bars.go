package game

import (
	"slices"

	"github.com/google/uuid"
)

// blocker_bars.go — #7550, ADR 0045's amendment of 2026-12-23: a "can't be
// blocked by <creatures>" rule (CR 509.1b) as data, for the view.
//
// A pair rule is a closure, so the view could carry it only as a label and
// a seat planning an attack read Questing Beast as blockable by a 1/1. A
// rule whose barred set is a comparison of power declares it as a
// BlockerBar. The declaration is also what the engine enforces:
// BlockRuleBarring builds the rule's Pair from it, so the two cannot
// disagree. A rule with no bar is left out of the view, never guessed at.

// BlockerBarKind is one comparison a BlockerBar makes. The values are wire
// tokens (protocol.BlockerBarView): never rename one.
type BlockerBarKind string

const (
	// BlockerPowerAtMost bars blockers with power Amount or less.
	BlockerPowerAtMost BlockerBarKind = "power_at_most"
	// BlockerPowerAtLeast bars blockers with power Amount or greater.
	BlockerPowerAtLeast BlockerBarKind = "power_at_least"
	// BlockerPowerGreater bars blockers with power greater than the
	// attacker's own. Amount is unused.
	BlockerPowerGreater BlockerBarKind = "power_greater_than_own"
	// BlockerPowerLess bars blockers with power less than the attacker's
	// own. Amount is unused.
	BlockerPowerLess BlockerBarKind = "power_less_than_own"
)

// BlockerBar is the set of blockers a rule refuses, as data. The zero
// value declares nothing.
type BlockerBar struct {
	Kind   BlockerBarKind
	Amount int
}

// Bars reports whether the bar refuses blocker for attacker. Both sides
// read the power the comparison rules use (CR 208.1, negative power
// included), live.
func (b BlockerBar) Bars(attacker, blocker *Card) bool {
	if attacker == nil || blocker == nil {
		return false
	}
	switch b.Kind {
	case BlockerPowerAtMost:
		return blocker.PowerForComparison() <= b.Amount
	case BlockerPowerAtLeast:
		return blocker.PowerForComparison() >= b.Amount
	case BlockerPowerGreater:
		return blocker.PowerForComparison() > attacker.PowerForComparison()
	case BlockerPowerLess:
		return blocker.PowerForComparison() < attacker.PowerForComparison()
	}
	return false
}

// BlockRuleBarring is "<the attackers binds accepts> can't be blocked by
// <the creatures bar refuses>". label is the barred set as the card prints
// it.
func BlockRuleBarring(binds func(g *Game, attacker, source *Card) bool, bar BlockerBar, label string) BlockRule {
	return BlockRule{
		Reason: BlockReasonCantBeBlockedBy,
		Label:  label,
		Bar:    bar,
		Binds:  binds,
		Pair: func(g *Game, attacker, blocker, source *Card) bool {
			return bar.Bars(attacker, blocker) && binds(g, attacker, source)
		},
	}
}

// BlockerBarsForEffect is every declared BlockerBar that binds a
// battlefield creature now, by the creature's instance ID: its own rule, an
// Equipment's or a lord's, one granted to it, the Ring's, and an effect's
// that lasts for a while. It reads the same two walks the block check does,
// so a rule lost with its ability is not listed. A bar two rules share is
// listed once.
//
// Caller holds g's read lock with fresh layers.
func (g *Game) BlockerBarsForEffect() map[uuid.UUID][]BlockerBar {
	if g == nil || g.Battlefield == nil {
		return nil
	}
	var out map[uuid.UUID][]BlockerBar
	collect := func(r BlockRule, source *Card) bool {
		if r.Bar.Kind == "" || r.Binds == nil {
			return true
		}
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if !c.IsCreature() || slices.Contains(out[c.InstanceID], r.Bar) || !r.Binds(g, c, source) {
				continue
			}
			if out == nil {
				out = map[uuid.UUID][]BlockerBar{}
			}
			out[c.InstanceID] = append(out[c.InstanceID], r.Bar)
		}
		return true
	}
	g.forEachBlockRuleLocked(collect)
	g.forEachScopedBlockRuleLocked(collect)
	return out
}

// AttackerBarKind is one comparison an AttackerBar makes of the attacker's
// power (#8392). The values are wire tokens (protocol.AttackerBarView):
// never rename one.
type AttackerBarKind string

const (
	// AttackerPowerAtMost bars attackers with power Amount or less.
	AttackerPowerAtMost AttackerBarKind = "power_at_most"
	// AttackerPowerAtLeast bars attackers with power Amount or greater.
	AttackerPowerAtLeast AttackerBarKind = "power_at_least"
)

// AttackerBar is the set of attackers a blocker-side rule keeps a blocker
// from blocking, as data (#8392): Sidar Kondo of Jamuraa's "creatures with
// power 2 or less", Ironclaw Orcs' "creatures with power 2 or greater". The
// zero value declares nothing.
type AttackerBar struct {
	Kind   AttackerBarKind
	Amount int
}

// Bars reports whether the bar refuses attacker, by the power the
// comparison rules use (CR 208.1), live.
func (b AttackerBar) Bars(attacker *Card) bool {
	if attacker == nil {
		return false
	}
	switch b.Kind {
	case AttackerPowerAtMost:
		return attacker.PowerForComparison() <= b.Amount
	case AttackerPowerAtLeast:
		return attacker.PowerForComparison() >= b.Amount
	}
	return false
}

// BlockRuleBarringAttackers is "<the blockers binds accepts> can't block
// <the attackers bar refuses>" (CR 509.1b). label is the whole clause as a
// sentence fragment, as CantBlockAttackers' is.
func BlockRuleBarringAttackers(binds func(g *Game, blocker, source *Card) bool, bar AttackerBar, label string) BlockRule {
	return BlockRule{
		Reason:       BlockReasonCantBlockAttacker,
		Label:        label,
		AttackerBar:  bar,
		BindsBlocker: binds,
		Pair: func(g *Game, attacker, blocker, source *Card) bool {
			return bar.Bars(attacker) && binds(g, blocker, source)
		},
	}
}

// AttackerBarsForEffect is every declared AttackerBar that binds a
// battlefield creature now as a blocker, by the creature's instance ID. It
// reads the same two walks BlockerBarsForEffect does. A bar two rules
// share is listed once.
//
// Caller holds g's read lock with fresh layers.
func (g *Game) AttackerBarsForEffect() map[uuid.UUID][]AttackerBar {
	if g == nil || g.Battlefield == nil {
		return nil
	}
	var out map[uuid.UUID][]AttackerBar
	collect := func(r BlockRule, source *Card) bool {
		if r.AttackerBar.Kind == "" || r.BindsBlocker == nil {
			return true
		}
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if !c.IsCreature() || slices.Contains(out[c.InstanceID], r.AttackerBar) || !r.BindsBlocker(g, c, source) {
				continue
			}
			if out == nil {
				out = map[uuid.UUID][]AttackerBar{}
			}
			out[c.InstanceID] = append(out[c.InstanceID], r.AttackerBar)
		}
		return true
	}
	g.forEachBlockRuleLocked(collect)
	g.forEachScopedBlockRuleLocked(collect)
	return out
}
