package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f107_helpers.go — shared pieces for GAP7 batch f107, the Alchemy
// seek cards (S82, #6479, seam S7-03).

// SeekFromTop is "seek <quality> from among the top N cards of your library"
// (Trove Mage): the cards that qualify are chosen among only the top N cards,
// at random, from the keyed pick stream, and put into the hand (seek.go,
// seam S7-03). Nothing is revealed or searched; with fewer than N cards the
// whole library is the pool.
type SeekFromTop struct {
	Top   int
	N     int
	Match func(c game.Card) bool
}

// Apply picks and moves the cards.
func (s SeekFromTop) Apply(ctx *Context) error {
	player := ctx.Controller()
	p := ctx.Game.PlayerByIDForEffect(player)
	if p == nil || p.Library == nil || s.N <= 0 {
		return nil
	}
	var cands []uuid.UUID
	// The top of a library is the end of its slice.
	for i := len(p.Library.Cards) - 1; i >= 0 && len(p.Library.Cards)-i <= s.Top; i-- {
		c := p.Library.Cards[i]
		if s.Match == nil || s.Match(c) {
			cands = append(cands, c.InstanceID)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	ids := ctx.Game.ChooseAtRandomForEffect(RandomDraw(ctx), cands, s.N)
	NoteSeek(ctx, player, len(ids))
	return ctx.Game.TakeFromLibraryToHandKeyedForEffect(player, ids, game.KeyedTail{})
}
