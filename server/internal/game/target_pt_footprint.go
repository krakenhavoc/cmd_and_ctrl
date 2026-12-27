package game

import "github.com/google/uuid"

// target_pt_footprint.go — power and toughness set on chosen targets until
// end of turn (#8657): Inversion Behemoth's switch (layer 7d, CR 613.4d) and
// Octavia, Living Thesis's base 8/8 (layer 7b, CR 613.4b).
//
// Either step registers one record pinned to each chosen target still on
// the battlefield and emits no event, the way a pump of the source does
// (FootprintPumpSource). So each such target is pumped: written, and a
// rules read when it bears a static (markRulesLocked). Another item that
// writes the target, or changes what a static reading it sees
// (charReads), ties with the step. The record can still kill the target
// as state-based actions follow the resolution (CR 704.5f, CR 704.5g),
// and the step emits no death, so it is described only while no target
// can die of it: a switch of a creature whose power is above the damage
// marked on it, a base toughness above that damage.

// FootprintSwitchTargetsPT: switch the power and toughness of each chosen
// target creature until end of turn.
const FootprintSwitchTargetsPT FootprintKind = "switch_targets_pt"

// FootprintBasePTTargets: each chosen target creature has base power and
// toughness N/N until end of turn (Toughness is N).
const FootprintBasePTTargets FootprintKind = "base_pt_targets"

// addTargetPTLocked adds a FootprintSwitchTargetsPT or
// FootprintBasePTTargets step.
//
// Caller must hold g.mu.
func (g *Game) addTargetPTLocked(a *triggerAccess, s FootprintStep, targets []uuid.UUID) bool {
	if s.Kind == FootprintBasePTTargets && s.N <= 0 {
		return false
	}
	for _, id := range targets {
		a.reads[id] = true
		c := findBattlefieldCard(g, id)
		if c == nil {
			// Gone: the record is not made (CR 608.2b).
			continue
		}
		if !c.IsCreature() || !c.ToughnessIsKnown() {
			return false
		}
		switch s.Kind {
		case FootprintSwitchTargetsPT:
			// Its toughness becomes its power.
			if c.CurrentPower() <= c.DamageMarked {
				return false
			}
		case FootprintBasePTTargets:
			// The base is N; a toughness change already on it (a -1/-1
			// counter, a shrink) stays on top. Only a target with no
			// damage marked and no net loss of toughness is described.
			if c.DamageMarked > 0 || c.CurrentToughness() < c.Toughness {
				return false
			}
		}
		a.pumped[id] = true
		a.charReads = true
	}
	return true
}
