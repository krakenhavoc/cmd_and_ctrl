package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// held_removal_sacrifice.go is Config.HeldRemovalBeforeSacrifice (#9292, bot260,
// a sacrifice-outlet audit).
//
// #6596's hold keeps instant removal back for an opponent's turn
// (hold_removal.go), and the window's take is then the best move left.
// When that take is an activation that sacrifices permanents to remove
// the very target the held card was kept for, the bot pays the dearer
// price for the same removal. At seed 2600102 round 11 the bot held
// Generous Gift for Avenger of Zendikar (+99.92) and then exiled it with
// Teysa, Orzhov Scion (+87.35), sacrificing Selfless Spirit, Teysa herself
// and its commander Teysa Karlov: its whole board, for what the Gift in
// hand would have done for three mana.
//
// A take that removes the target now has already given up the hold's
// timing, so the held card's price is the one to compare: when a held
// cast aimed at one of the take's targets is worth more, it is cast now
// in the take's place. A take that sacrifices nothing (a mana-only row)
// is left alone: spending it keeps the card.

// heldRemovalBeforeSacrifice is the held cast (an index into moves) that
// replaces take, and true, when take is an activation whose cost
// sacrifices permanents and a held removal cast worth more aims at one of
// its targets.
func (p *Policy) heldRemovalBeforeSacrifice(moves []legal.Move, take int, takeVal float64, held []int, heldVals []float64) (int, bool) {
	if !p.cfg.HeldRemovalBeforeSacrifice || take < 0 || moves[take].Kind != legal.KindActivate {
		return -1, false
	}
	ap := decode[activateParams](moves[take].Params)
	if len(ap.SacrificeIDs) == 0 || len(ap.Targets) == 0 {
		return -1, false
	}
	aimed := map[string]bool{}
	for _, t := range ap.Targets {
		if t.ID != "" {
			aimed[t.ID] = true
		}
	}
	best, bestVal := -1, takeVal
	for k, h := range held {
		if h < 0 || heldVals[k] <= bestVal || moves[h].Kind != legal.KindCast {
			continue
		}
		for _, t := range decode[castParams](moves[h].Params).Targets {
			if aimed[t.ID] {
				best, bestVal = h, heldVals[k]
				break
			}
		}
	}
	return best, best >= 0
}
