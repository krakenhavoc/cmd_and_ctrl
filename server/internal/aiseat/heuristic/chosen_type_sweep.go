package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chosen_type_sweep.go is bot254's Config.ChosenTypeSweepPricesPick
// (#9123): the bot's own cast of a sweep that spares the creature type
// its caster names is priced at the type the bot would name.
//
// Kindred Dominance ("Choose a creature type. Destroy all creatures that
// aren't of the chosen type.") declares Sweep{creatures, destroy,
// Partial, SparesChosenType}, and sweepShare read Partial as half of
// every creature it matches. But the caster names the type, and
// #7756's ChosenTypeKeepsMost (chosen_type_keep.go) already names the
// one that keeps the most as the spell resolves, from the bot's own
// creature types, which are all legal offers. So the cast was priced at
// half of a sweep whose outcome the bot controls. At 17 life on seed
// 25400501's round 11, Kindred Dominance would have kept Yuriko (a
// Ninja) and destroyed eight opposing creatures, three of them
// commanders. It was +3.59, and Fallen Shinobi (+5.46) was cast instead.
//
// With the switch on, a cast's SparesChosenType sweep is read without
// Partial, and the creatures of the type the bot would name (any
// controller's) join the cast's spares. The type is the one
// chosenTypeKeepValue would answer: the best of the bot's own
// creatures' types, each of its own creatures of it at what losing it
// costs and each opposing one at minus its value. legal offers only the
// bot's own types, so the best of them is named even when it spares an
// opposing creature too. With no creature of its own, nothing more is
// spared. Only the bot's casts are priced this way: an opponent's
// cast of the same card is still read as Partial, since that seat names
// the type. Off (the baseline and the
// arena's `heuristic-without:ChosenTypeSweepPricesPick`), the cast reads
// as Partial alone, as before.
//
// Read whole, the deaths count for every reader that asks what the sweep
// kills. A half share is no death, so sweepDrainLoss had never charged
// Kindred Dominance for an opponent's death drains. In #8272's window
// (bot129's seed 12901000, round 10) the bot at 14 life priced it at
// +65.77 against fourteen creatures of the seat with Cauldron of Essence,
// whose drains on those deaths are the bot's whole life. It is refused
// now.

// chosenTypeSweeps is sweeps with every SparesChosenType sweep read
// exactly, and spares with the creatures of the type the bot would name
// added. It returns sweeps and spares unchanged with the switch off or
// with no such sweep.
func (p *Policy) chosenTypeSweeps(st *state, sweeps []protocol.SweepView, spares map[string]bool) ([]protocol.SweepView, map[string]bool) {
	if !p.cfg.ChosenTypeSweepPricesPick {
		return sweeps, spares
	}
	var out []protocol.SweepView
	for i := range sweeps {
		if !sweeps[i].SparesChosenType {
			continue
		}
		if out == nil {
			out = append([]protocol.SweepView(nil), sweeps...)
		}
		out[i].Partial = false
	}
	if out == nil {
		return sweeps, spares
	}
	t := st.chosenSweepType(p.cfg, out)
	if t == "" {
		return out, spares
	}
	merged := make(map[string]bool, len(spares))
	for id := range spares {
		merged[id] = true
	}
	for _, c := range st.bfCards() {
		if isCreature(c) && hasSubtypeWord(c, t) {
			merged[c.InstanceID] = true
		}
	}
	return out, merged
}

// chosenSweepType is the creature type the bot would name for its own
// SparesChosenType sweeps (exact reads, Partial cleared): the type among
// its own creatures whose naming keeps the most, as chosenTypeKeepValue
// prices it (ties to the first alphabetically), or "" when the bot has no
// creature with a type.
func (st *state) chosenSweepType(cfg Config, sweeps []protocol.SweepView) string {
	types := map[string]bool{}
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		_, after, ok := strings.Cut(c.TypeLine, "—")
		if !ok {
			continue
		}
		for _, w := range strings.Fields(strings.ToLower(after)) {
			types[w] = true
		}
	}
	best, bestV := "", 0.0
	for t := range types {
		var v float64
		for _, c := range st.bfCards() {
			if !isCreature(c) || !hasSubtypeWord(c, t) {
				continue
			}
			share := 0.0
			for i := range sweeps {
				if sweeps[i].SparesChosenType {
					share = max(share, st.sweepShare(c, &sweeps[i], 0))
				}
			}
			if share == 0 {
				continue
			}
			if c.Controller == st.me {
				v += share * st.sacrificeLoss(cfg, c)
			} else {
				v -= share * st.permanentValue(c)
			}
		}
		if best == "" || v > bestV || v == bestV && t < best {
			best, bestV = t, v
		}
	}
	return best
}
