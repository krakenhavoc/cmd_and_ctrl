package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sacrificed_engine_cost.go is Config.SacrificeCostKeepsEngines (#9470,
// data137): a creature sacrificed to pay an activated ability's or a
// spell's cost costs what it makes, and a stolen commander what an own
// commander does.
//
// Seed 13570101, turn 9: the bot had stolen an opponent's commander,
// Chatterfang, Squirrel General, and gave it up as the one Squirrel of its
// own "{B}, Sacrifice X Squirrels: Target creature gets +X/-X" to kill
// Warkite Marauder, a 2/1. sacrificeCost charged Chatterfang its board value
// in full, body and rows: nothing marked it down for being borrowed. But
// OutletChargesCommander (#8554) adds the deck's best card and the recast
// for the bot's OWN commander only, and the engine terms an edict charges
// (#7401's engineLoss) were never read for a cost.
//
// With the switch on both are charged, at the two places #8554 charges:
//
//   - engineLoss: what the creature's anthems and grants give the creatures
//     that stay, its landfall payoffs and its declared yield.
//   - for a commander the bot controls and does not own, CommanderBonus and
//     one CommanderTax, the charge for the bot's own never cast before. The
//     bot cannot cast a stolen commander again at any price, and its owner
//     can, so it is not the cheaper of the two to lose.
//
// Both are scaled by the chance the bot keeps the creature (dyingAnyway). A
// creature that goes back to its owner or leaves this turn anyway (Act of
// Treason, Sneak Attack) is charged neither, so it is as good to sacrifice
// as before.

// sacrificedEngineCharge is what sacrificing `ids` to pay a cost adds for
// the creatures among them; zero with the switch off.
func (p *Policy) sacrificedEngineCharge(st *state, ids []string) float64 {
	if !p.cfg.SacrificeCostKeepsEngines {
		return 0
	}
	var gone map[string]bool
	var v float64
	for _, id := range ids {
		c := st.bf[id]
		if c == nil || !isCreature(c) || c.Controller != st.me || st.goneByEndOfTurn(c) || p.exiledAnyway(st, c) {
			continue
		}
		if gone == nil {
			gone = make(map[string]bool, len(ids))
			for _, x := range ids {
				gone[x] = true
			}
		}
		charge := p.engineLoss(st, c, gone)
		if c.IsCommander && c.Owner != "" && c.Owner != st.me {
			charge += p.cfg.CommanderBonus + st.w.CommanderTax
		}
		if p.cfg.SacrificeDyingAnyway {
			charge *= 1 - p.dyingAnyway(st, c)
		}
		v += charge * st.sacrificeReturnKeep(p.cfg, c)
	}
	return v
}

// goneByEndOfTurn reports whether the bot loses c this turn whatever it
// does: control of it ends with the turn, or a waiting delayed trigger takes
// it away.
func (st *state) goneByEndOfTurn(c *protocol.CardView) bool {
	if st.leavingHow(c) != "" {
		return true
	}
	if c.Owner == "" || c.Owner == st.me {
		return false
	}
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == st.me {
			return st.controlEndsThisTurn(i, c.InstanceID)
		}
	}
	return false
}
