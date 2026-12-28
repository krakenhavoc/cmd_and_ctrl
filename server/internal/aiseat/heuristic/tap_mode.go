package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// tap_mode.go is Config.TapPicksReadChosenMode (#9596, judged118): an
// activated row whose chosen bullet declares that it only taps its pick
// (TargetPurpose.Taps on the bullet's purpose) is priced by what the tap
// stops, as #7627's row that declares it is (tap_entries.go).
//
// Koma, Cosmos Serpent's "Sacrifice another Serpent: Choose one — Tap
// target permanent. Its activated abilities can't be activated this turn;
// or Koma gains indestructible until end of turn." declares `restrict` and
// `survive` on the row and nothing on its picks, so its tap bullet was
// priced as removal of the pick, scaled by its worth, whatever its state.
// At the Nauctis preview table the bot sacrificed The Noble Serpent, an
// eight-mana 7/9, to tap a Giggling Skitterspike that was already tapped,
// in its own declare attackers step (seed 11800201 turn 9, +2.23), and
// again to tap a Skysovereign for a turn (+1.59).
//
// tapRowValue reads only the row's own purpose, which a modal row does
// not carry for one bullet. This reads the bullet the move chose. Koma's
// bullet also stops the pick's activated abilities this turn; that lock is
// not priced (koma_cosmos_serpent.go says so), which errs toward using
// Koma less.

// tapModeValue is tapRowValue for the one bullet `modes` names on row:
// ok is false unless that bullet declares that it only taps.
func (p *Policy) tapModeValue(st *state, row *protocol.ActivatedAbilityView, modes []int, targets []targetRef) (float64, bool) {
	if !p.cfg.TapPicksReadChosenMode || row == nil || row.Modes == nil || len(modes) != 1 || len(targets) == 0 {
		return 0, false
	}
	i := modes[0]
	if i < 0 || i >= len(row.Modes.Options) {
		return 0, false
	}
	e := p.onlyTapsPurpose(row.Modes.Options[i].Purpose)
	if e == nil {
		return 0, false
	}
	var creatures []*protocol.CardView
	var v float64
	for _, t := range targets {
		c, own := p.tapEntryPick(st, t, e)
		if c != nil {
			creatures = append(creatures, c)
		}
		v += own
	}
	return v + p.tapPicksValue(st, creatures), true
}
