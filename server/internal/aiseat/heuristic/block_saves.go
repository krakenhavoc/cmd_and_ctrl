package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_saves.go is Config.BlockKillSaves (#6701): a block's kill that
// the attacking player can undo for free.
//
// In a judged window (judged-8b0e9057-535-s1) Teysa Karlov (2/4, a
// commander) attacked beside Selfless Spirit, and the bot double-blocked
// her with a Thopter and Master of Etherium: together they deal 4 and
// kill her, and she kills Master. Selfless Spirit's "Sacrifice this
// creature: creatures you control gain indestructible" costs no mana and
// no tap, so the attacking player keeps Teysa for the Spirit and the bot
// loses Master for a Spirit. The judge traded the Thopter for the Spirit
// instead: the Spirit is lost whichever way its controller plays it.
//
// With the switch on, killing an attacker is worth at most what saving
// it costs its controller, when that player controls a row declared
// `survive` whose Saves class covers the attacker and whose cost is no
// mana and no tap of a tapped or creature source: the saver's own kill
// value for a row that sacrifices it, nothing for a row that costs
// nothing at all. A row with a mana cost is left out: whether the
// attacking player kept the mana is the trick risk BlockTradeCosts
// already prices.

// killSaveCap is what the attacking player's cheapest free save of atk
// costs that player, and true when there is one.
func (p *Policy) killSaveCap(st *state, atk *protocol.CardView) (float64, bool) {
	if !p.cfg.BlockKillSaves || atk == nil || atk.Controller == "" {
		return 0, false
	}
	best, found := 0.0, false
	for _, c := range st.bf {
		if c.Controller != atk.Controller || c.Unimplemented || c.InstanceID == atk.InstanceID {
			continue
		}
		for i := range c.ActivatedAbilities {
			r := &c.ActivatedAbilities[i]
			if !freeSaveRow(c, r) || !sweepClassHolds(atk, r.Purpose.Saves.Matches) {
				continue
			}
			v := 0.0
			if r.SacrificeSelf {
				v = p.tradeKillBase(st, c)
			}
			if !found || v < best {
				best, found = v, true
			}
		}
	}
	return best, found
}

// freeSaveRow reports whether row r of src keeps its controller's
// permanents through combat damage (a declared `survive` with a Saves
// class) for no mana: its only cost is the source's sacrifice or a tap
// of an untapped noncreature source.
func freeSaveRow(src *protocol.CardView, r *protocol.ActivatedAbilityView) bool {
	if r.Purpose == nil || r.Purpose.Saves == nil || !r.Purpose.Declares("survive") {
		return false
	}
	if r.ManaCost != "" || (r.ChargedManaCost != nil && *r.ChargedManaCost != "") {
		return false
	}
	if r.TapCost && (src.Tapped || isCreature(src)) {
		return false
	}
	cp := *r
	cp.SacrificeSelf = false
	return rowCostsOnlyManaAndTaps(&cp)
}
