package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_draw_wait.go is Config.TapDrawCreaturesWait (#9785): a card-flow
// row on the bot's own creature that costs only {T} waits in the bot's
// own main phase for the end step before its turn.
//
// In bot282's arena games (develop b0e0ebc8f, seeds 28200–28207 on the
// mono-red-aggro / simic-ramp / esper-control / mono-black-aristocrats
// table) Loran of the Third Path's "{T}: You and target opponent each
// draw a card." was taken twice in its controller's postcombat main with
// the land drop used: once with one land untapped (seed 28201, turn 7),
// once before a cleanup that discarded Dimir Signet (seed 28206, turn 6).
// Tapped in the bot's own turn, the creature cannot block on any
// opponent's turn, the opponent it picks draws a turn cycle earlier, and
// the card may be discarded to hand size. ADR 0126 §5's leftover window
// takes the same row in the end step before the bot's turn (seed 28201,
// turn 10), where none of that is lost and the card arrives in time.
//
// activation_wait.go's ActivationsWaitOffTurn (#7217) holds a tap-only
// card-flow row only while the bot has no mana at all, and never one
// with a target. With this switch on, in the bot's own main phase with
// the stack empty, a card-flow row (cardFlowEffect) that costs only the
// {T} of the bot's own untapped creature, and picks at most players,
// waits unless what it draws is usable this turn, as eot_draws.go judges
// a draw instant:
//
//   - the land drop is open and no land is on offer (landDropFindable);
//   - or eotDrawSpare mana is untapped, no cast is on offer (so the mana
//     has no other use this turn and the card drawn is the bot's one
//     chance to use it), and the draw doesn't put the hand over its
//     maximum size, so the card is not discarded in the cleanup.
//
// Both logged windows had casts on offer that the bot held for the
// opponents' turns (Hero's Downfall, Path to Exile): the card Loran drew
// would have waited too.

// tapDrawWaits reports whether m is a creature's tap-only card-flow row
// that waits for the end step before the bot's turn.
func (p *Policy) tapDrawWaits(st *state, moves []legal.Move, m legal.Move) bool {
	if !p.cfg.TapDrawCreaturesWait || !p.cfg.LeftoverWindows || !st.sorcerySpeed || st.seat == nil || m.Kind != legal.KindActivate {
		return false
	}
	if c := m.Cost; c != nil && (c.Mana != "" || c.Loyalty != 0) {
		return false
	}
	ap := decode[activateParams](m.Params)
	for _, t := range ap.Targets {
		if t.Kind != "player" {
			return false
		}
	}
	if len(ap.SacrificeIDs) > 0 {
		return false
	}
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || src.Controller != st.me || !isCreature(src) || src.Tapped ||
		!row.TapCost || row.SorcerySpeed || row.ManaCost != "" || !cardFlowEffect(row) {
		return false
	}
	if !p.costsOnlyManaAndTaps(st, m) {
		return false
	}
	return !st.tapDrawUsableNow(moves, row)
}

// tapDrawUsableNow reports whether a card row draws now could be used
// this turn: a land drop to find, or spare mana and room in hand.
func (st *state) tapDrawUsableNow(moves []legal.Move, row *protocol.ActivatedAbilityView) bool {
	if st.landDropFindable(moves) {
		return true
	}
	if st.myMana < eotDrawSpare || indexOfKind(moves, legal.KindCast) >= 0 {
		return false
	}
	draws := 1
	if row.Purpose != nil && row.Purpose.Draws > draws {
		draws = row.Purpose.Draws
	}
	hand := max(st.seat.Hand.Count, len(st.seat.Hand.Cards))
	return st.seat.MaxHandSize < 0 || hand+draws <= st.seat.MaxHandSize
}
