package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// goad_mode.go is #9698's Config.PriceChosenGoadMode: Ransom Note's
// "{2}, Sacrifice this artifact: Choose one — cloak …; goad target
// creature; or draw a card." declares one purpose for the whole row, an
// answer and a draw. So its goad bullet was priced as removal plus a card
// (+10.66 at a 2HG table, seed 13581003 turn 5), and never reached
// goadPickValue, whose team and late-window readings (#9601) it needs.
//
// When every bullet the move chooses has no purpose of its own and only
// goads, the row is priced as a goad row: goadRowPicks prices its picks,
// and the row's declared purpose, which the goad bullet doesn't do, is
// dropped. The draw bullet keeps the row's purpose for now.

// goadModeChosen reports a modal row whose chosen bullets all only goad.
func (p *Policy) goadModeChosen(row *protocol.ActivatedAbilityView, modes []int) bool {
	if !p.cfg.PriceChosenGoadMode || row == nil || row.Modes == nil || len(modes) == 0 {
		return false
	}
	for _, i := range modes {
		if i < 0 || i >= len(row.Modes.Options) {
			return false
		}
		if b := &row.Modes.Options[i]; b.Purpose != nil || !goadOnlyLabel(b.Label) {
			return false
		}
	}
	return true
}
