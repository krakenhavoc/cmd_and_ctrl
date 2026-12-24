package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// edict_sacrifice.go is #7915: which triggered edicts only make players
// sacrifice (game.Purpose.EdictSacrifices).
//
// Smart auto-pass reads an opponent's untargeted triggered row that
// declares `remove` and no Sweep as an edict (internal/legal's
// abilityReaches). #7704 dropped `survive` under a sweep whose every How
// is a sacrifice, because indestructible and regeneration stop only
// destruction (CR 702.12b, 701.19a) and a sacrifice is not destruction
// (CR 701.21a). An edict declares no How, so it kept `survive`: Flawless
// Maneuver stopped you under Grave Pact's trigger.
//
// Almost every such edict sacrifices, but not all (Chaos Defiler destroys
// one at random), and a label is no reliable reading. What the registry
// can see is a row whose Effect is a Do of primitives (DoStepsOf, as
// source_blind.go reads it): when every step is an EachPlayerSacrifices
// with nothing keyed after it, the row only makes players sacrifice. Any
// other row, a Build, a target or a mode clause keeps the flag off, and
// keeps `survive`: a missed answer costs the player more than an extra
// stop.

// EdictSacrificesRow reports whether a triggered row only makes players
// sacrifice: no Build, target or mode clause, `remove` and no Sweep
// declared, and an Effect that is a non-empty Do of EachPlayerSacrifices
// steps with no keyed continuation.
func EdictSacrificesRow(t game.TriggeredAbility) bool {
	if t.Build != nil || t.Targets != nil || t.TargetsFrom != nil || t.Modes != nil || t.TargetsFromReadsBoard {
		return false
	}
	if !t.Purpose.Answers.Has(game.AnswerRemove) || !t.Purpose.Sweep.IsZero() {
		return false
	}
	steps, ok := DoStepsOf(t.Effect)
	if !ok || len(steps) == 0 {
		return false
	}
	for _, s := range steps {
		e, ok := s.(EachPlayerSacrifices)
		if !ok || e.Keyed != (EdictThen{}) {
			return false
		}
	}
	return true
}

// classifyEdictSacrifices sets EdictSacrifices on every triggered row of
// a definition, overwriting whatever the row carried: the flag is the
// registry's to set, never a card file's.
func classifyEdictSacrifices(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		d.Triggered[i].Purpose.EdictSacrifices = EdictSacrificesRow(d.Triggered[i])
	}
}
