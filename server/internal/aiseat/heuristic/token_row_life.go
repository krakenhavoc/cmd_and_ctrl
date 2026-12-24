package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// token_row_life.go is Config.TokenRowsPayLife (#7656), a third kind of
// declared row for declared_life.go.
//
// costValue adds LifePayoff (0.35 a point) for the life a move pays, as a
// stand-in for a payoff the bot cannot read. A row whose purpose declares
// `makes_blocker` says what the life buys: a body, the same one at any
// price. Trading Post's "{1}, {T}, Pay 1 life: Create a 0/1 white Goat"
// was +0.73, of which 0.23 was the life, and in judged-c16e9b3f-1975-s2
// that beat cracking one of ten Bloods for a card (+0.50). A dearer price
// must not make the same Goat a better play.
//
// With the switch on such a row keeps its own price (ActivateBase, or
// what its tokens are declared worth) and the life is charged as
// DeclaredRowsPayLife charges it. Needs DeclaredRowsPayLife.

// tokenRowPaysLife reports whether an activated row declares that it makes
// a blocker, so the life it costs is only a cost.
func (p *Policy) tokenRowPaysLife(row *protocol.ActivatedAbilityView) bool {
	return p.cfg.TokenRowsPayLife && row != nil && row.Purpose != nil && row.Purpose.Answers != nil &&
		slices.Contains(*row.Purpose.Answers, "makes_blocker")
}
