package heuristic

// keep_mana_fit.go is Config.KeepGenericFitsNeed (data205).
//
// payWith takes a cost's generic mana from the least flexible sources
// left, one source at a time, and a source that makes two mana counts
// both toward it. Between two sources as flexible it kept the board's
// order, so for one generic still needed it could book Sol Ring's
// {C}{C} over a Forest. In seed 20505000 (blc-squirreled-away, round 4)
// the turn plan was "Plaguecrafter → Pawn of Ulamog" from Necroblossom
// Snarl, Sol Ring, a Swamp, a Forest and Vernal Fen. Pawn's {1}{B}{B}
// was reserved from the Swamp, the Snarl and Sol Ring, which left
// Plaguecrafter's {2}{B} two sources and short, so the plan's keep
// decided no later member fit beside the cast and reserved nothing.
// The auto-tapper then paid Plaguecrafter with the Swamp, the Forest and
// Vernal Fen, and Pawn's two black pips were out of reach for the turn.
// Booked from the Forest, Pawn leaves Sol Ring and Vernal Fen, which pay
// Plaguecrafter.
//
// giveBackSpill (#9907) returns a pick the spill covers, but only an
// earlier one; a spill made by the one pick it takes cannot be given
// back. This stops it being made.

// genericBetter reports whether source i is a better generic pick than j
// with need mana still to pay: better's order, except that between two as
// flexible (and both or neither a mana creature) the one that makes no
// more than need comes first.
func (k *manaKeep) genericBetter(i, j, need int, better func(int, int) bool) bool {
	if k.genericFits {
		a, b := k.sources[i], k.sources[j]
		if a.colours == b.colours && a.creature == b.creature {
			if oa, ob := len(a.units) > need, len(b.units) > need; oa != ob {
				return !oa
			}
		}
	}
	return better(i, j)
}
