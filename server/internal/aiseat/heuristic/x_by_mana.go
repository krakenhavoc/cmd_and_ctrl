package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// x_by_mana.go is Config.XCardsByMana (#9420): a card with {X} in its cost
// that the bot holds, or would draw next, is priced at the X its mana
// sources could pay, not at X = 0.
//
// {X} counts as nothing in a mana value off the stack (CR 202.3e), and a
// creature that enters with X counters is printed 0/0. Both are the rules'
// answer and neither is what the card is worth to a player who will cast it:
// an explore binned Walking Ballista on seven mana as a 0/0 for nothing, and
// a forced discard pitched Genesis Hydra first of six cards.
//
// It is read in two places: the keep value of a card in hand (handKeepValue,
// which every discard goes through) and the worth of the next draw
// (drawValue: explore, clash, scry, surveil and the library's top order). A
// pick out of the library or a graveyard keeps its own prices. A card put
// straight onto the battlefield enters with X = 0, and the prices of those
// (returnedPermanentValue, puts.go, cardValue itself) do not come here.

// xByMana is card c as a cast with every one of `sources` mana would make
// it: its {X} announced and, for a creature, the body those counters give.
// X is at least 1, so a card the bot can't cast yet is short of its mana
// rather than free. c itself comes back when it has no {X} or the switch is
// off; the view is not touched.
func (st *state) xByMana(cfg Config, c *protocol.CardView, sources int) *protocol.CardView {
	if !cfg.XCardsByMana || c == nil {
		return c
	}
	xs := strings.Count(c.ManaCost, "{X}")
	if xs == 0 {
		return c
	}
	x := max((sources-manaValue(c.ManaCost, 0))/xs, 1)
	sized := *c
	sized.ManaCost = strings.ReplaceAll(c.ManaCost, "{X}", "{"+strconv.Itoa(x)+"}")
	if !isCreature(c) {
		return &sized
	}
	switch {
	case c.Purpose != nil && c.Purpose.EntryCounters != nil:
		for _, e := range *c.Purpose.EntryCounters {
			if e.AmountIsX && e.Kind == "+1/+1" {
				sized.Power += x
				sized.Toughness += x
			}
		}
	case c.Toughness <= 0 && (c.Purpose == nil || c.Purpose.SizeCounts == ""):
		// Nothing says what X does, but a 0/0 for {X} would die as it
		// enters if X gave it no size.
		sized.Power += x
		sized.Toughness += x
	}
	return &sized
}

// revealedX is a card off the reveal strip (revealedCard) as xByMana reads
// one. The strip shows no size, and the stand-in, a body of its mana value,
// is not a size {X} adds to: an {X} creature is a printed 0/0.
func (st *state) revealedX(cfg Config, c *protocol.CardView) *protocol.CardView {
	if !cfg.XCardsByMana || c == nil || !isCreature(c) || !strings.Contains(c.ManaCost, "{X}") {
		return c
	}
	bare := *c
	bare.Power, bare.Toughness = 0, 0
	return &bare
}
