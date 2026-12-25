package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// discard_dead_sacrifice.go is #8232's Config.DiscardSeesDeadSacrifices:
// a discard to pay a spell's additional cost (ADR 0126 §7's discardCost)
// of a hand card that its own sacrifice cost keeps from being cast.
//
// judged-9ebccc00-2282-s1 (seed 7878106, seat 1, round 13): heads-up at
// 24 life, the hand Deadly Dispute and Thrill of Possibility, Izoni the
// seat's only creature. Every cast of Deadly Dispute sacrificed Izoni and
// was priced -5.55 (89 offers in 24 games, none cast), but Thrill
// pitching it was charged Deadly Dispute's whole card value, the
// mana-value proxy, and came to exactly 0.00: the bot held Thrill for two
// rounds. #7242's dead-card rules price a card the bot discards to an
// effect (handKeepValue), and do not reach this discard.
//
// A hand card whose additional cost sacrifices a permanent, and every
// permanent that sacrifice may take costs the bot at least what the card
// does once it resolves (sacrificeCost against resolvedValue), is a card
// the bot will not cast as the board stands. It keeps half its price as
// a discard (deadSacrificeShare): a Treasure or a token made later would
// make it live again, so it is not priced as nothing. A Deadly Dispute
// with a Treasure or a spare token to give up keeps its whole price.

// deadSacrificeDiscardShare is the share of its card value a discard of
// such a card costs.
const deadSacrificeDiscardShare = 0.5

// deadSacrificeShare is the share of hand card c's value its discard
// costs: deadSacrificeDiscardShare when its sacrifice finds nothing the
// bot would give up for it, else 1.
func (p *Policy) deadSacrificeShare(st *state, c *protocol.CardView) float64 {
	if !p.cfg.DiscardSeesDeadSacrifices || c == nil || isLand(c) || c.AdditionalCost == nil {
		return 1
	}
	opts := c.AdditionalCost.SacrificeOptions
	if opts == nil || opts.Min <= 0 && !opts.CountFromX {
		return 1
	}
	worth := p.resolvedValue(st, c)
	if worth <= 0 {
		return 1
	}
	for _, id := range opts.Cards {
		if p.sacrificeCost(st, []string{id}) < worth {
			return 1
		}
	}
	return deadSacrificeDiscardShare
}
