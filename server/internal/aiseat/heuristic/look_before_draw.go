package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// look_before_draw.go is #7647's Config.LookBeforeDraw: a free look at the
// top of the bot's library is taken in its upkeep, before its draw step.
//
// The Grim Captain's Locker's "{T}: Surveil 1." is priced at ActivateBase
// (0.50). That clears PassThreshold in the bot's main phase, so the bot
// did use it, but after the card it could have filtered was drawn: in the
// upkeep the bar is InstantThreshold (judged-9c22ffb1-603-s3). The source
// has just untapped and untaps again before the next upkeep, so the look
// is worth the same one activation a turn cycle, one draw earlier.
//
// So in the bot's own upkeep, stack empty and the draw step still to come,
// such a row clears PassThreshold, the bar it has in the main phase, when
// the upkeep costs nothing the main phase would have:
//
//   - its whole cost is {T} and its whole effect is the look, read as
//     activation_wait.go reads a card-flow row (cardFlowEffect), less the
//     rows that draw. One that costs mana still waits
//     (ActivationsWaitForMain). One that draws gives the same card in any
//     window, and Temple Bell's gives every opponent one, which
//     activation_wait.go keeps for the end step before the bot's turn;
//   - its source makes no mana, which the main phase would spend, and is
//     no creature, whose tap gives up an attack or a block;
//   - the library holds lookLibrary cards. Under a near-empty one there
//     is little to choose, and a surveil that took the last card would
//     leave the draw step an empty library.
//
// The row is priced as before; only its bar moves. The other two windows
// of #7647 need nothing here. An untapped {T} row waits for the end step
// before the bot's turn, stack empty, where ADR 0126 §5's leftover bar
// already takes it: one window later than each of those positions.

// lookLibrary is the fewest cards in the library that a look before the
// draw is taken for. The catalog's {T} rows look at one or two.
const lookLibrary = 5

// looksBeforeDraw reports whether m is a free look at the top of the
// bot's library, in its upkeep before the draw.
func (p *Policy) looksBeforeDraw(st *state, m legal.Move) bool {
	if !p.cfg.LookBeforeDraw || !st.beforeMyMain || st.step != "upkeep" || st.seat == nil || st.seat.Library.Count < lookLibrary ||
		!stepUpcoming(st.view, "draw") || m.Kind != legal.KindActivate || !p.costsOnlyManaAndTaps(st, m) {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me || isCreature(src) || producesMana(src) {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	return row != nil && row.TapCost && row.ManaCost == "" && strings.HasPrefix(row.Label, "{T}: ") &&
		cardFlowEffect(row) && !strings.Contains(strings.ToLower(row.Label), "draw")
}
