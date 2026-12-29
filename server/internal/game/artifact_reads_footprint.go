package game

import "github.com/google/uuid"

// artifact_reads_footprint.go — #9883: the trigger-order check's reading of
// an amount counted off the artifacts the item's controller controls
// (Pyreswipe Hawk's "+X/+0, where X is the greatest mana value among
// artifacts you control"). A narrower FootprintCondBoard, as
// FootprintCondLands is for lands (#8572): a pump of a creature that isn't
// an artifact, a scry or a draw changes no artifact, so it no longer
// conflicts with the read.

// FootprintCondArtifacts: a fact about the artifacts the item's controller
// controls and nothing else on the battlefield (which they are, their mana
// values), read through the layers as the item resolves.
const FootprintCondArtifacts FootprintCond = "artifacts"

// addArtifactReadLocked records a FootprintCondArtifacts read.
//
// Caller must hold g.mu.
func (g *Game) addArtifactReadLocked(a *triggerAccess) {
	a.artifactValueReads = true
}

// changesArtifactsOfLocked reports whether a can change what an item
// reading p's artifacts (artifactValueReads) sees. It is
// countMayChangeLocked's question (#9494) for a set that reads card types
// and mana values, with one widening: an item whose every step is a pump
// until end of turn or a condition changes neither of those (CR 613.4c), so
// its pumps are read past unless one is of an artifact p controls, or of an
// object the check can't find. markRulesLocked has already counted each
// pumped object as written, which is why the item has to be pumps alone.
// An entry that may be an artifact under p is entryJoinsReadSetLocked's.
//
// Caller must hold g.mu.
func (g *Game) changesArtifactsOfLocked(a *triggerAccess, p uuid.UUID, statics func() layerStatics) bool {
	joins := func(e footprintEntry) bool { return e.controller == p && e.mayBeArtifact(false) }
	if a.grantsTypes || a.rules || a.pumpRules || !pumpsAndConditionsOnly(a) {
		return a.grantsTypes || g.countMayChangeLocked(a, statics, true, joins)
	}
	for id := range a.pumped {
		if c, ok := g.LookupCardForEffect(id); !ok || (c.Controller == p && c.IsArtifact()) {
			return true
		}
	}
	rest := *a
	rest.pumped = nil
	rest.writes = map[uuid.UUID]bool{}
	for id := range a.writes {
		if !a.pumped[id] {
			rest.writes[id] = true
		}
	}
	return g.countMayChangeLocked(&rest, statics, true, joins)
}

// pumpsAndConditionsOnly reports an item whose every step is a
// pumpOnlySteps step or a FootprintCondition read.
func pumpsAndConditionsOnly(a *triggerAccess) bool {
	if len(a.steps) == 0 {
		return false
	}
	for _, s := range a.steps {
		if !pumpOnlySteps[s.Kind] && s.Kind != FootprintCondition {
			return false
		}
	}
	return true
}
