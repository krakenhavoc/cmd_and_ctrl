package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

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
	return p.freeSaveCost(st, atk, p.cfg.BlockSelfSaves)
}

// freeSaveCost is what atk's controller pays for its cheapest free save
// of atk, and true when it has one: a free save row (freeSaveRow) on
// another of its permanents whose Saves class covers atk, or, with self,
// atk's own (ownFreeSaveCost). killSaveCap reads it for a block, and
// keptPickPrice (destroy_kept_picks.go, #8222) for a destroy.
func (p *Policy) freeSaveCost(st *state, atk *protocol.CardView, self bool) (float64, bool) {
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
	// With self (Config.BlockSelfSaves for a block): atk's own free save.
	if !self {
		return best, found
	}
	if v, ok := p.ownFreeSaveCost(st, atk); ok && (!found || v < best) {
		best, found = v, true
	}
	return best, found
}

// ownFreeSaveCost is Config.BlockSelfSaves (#7477): what the attacker's
// own cheapest free save costs its controller, and true when it has one.
//
// In seed 7550107 (round 10, seat 3, blc-animated-army) Yahenni,
// Undying Partisan (6/6) attacked with "Sacrifice another creature:
// Yahenni gains indestructible until end of turn" and nine creatures to
// sacrifice. The bot double-blocked it with Brightcap Badger (3/4) and
// Bello, its commander (3/3), credited the kill, and lost both: the
// kill was never the bot's to take, since the attacking player can keep
// Yahenni for a token at any time. killSaveCap read only rows on the
// attacker's other permanents, which declare a Saves class; a row on
// the attacker that covers only itself declares none.
//
// A row of atk's counts when it declares `survive` with no Saves class
// (it keeps its own source), costs no mana and no tap, and its only
// other cost is a sacrifice of another permanent its controller has:
// the price is the cheapest of those (tradeKillBase, what its death is
// worth to the bot). A row with no cost at all is worth nothing.
func (p *Policy) ownFreeSaveCost(st *state, atk *protocol.CardView) (float64, bool) {
	if atk.Unimplemented {
		return 0, false
	}
	best, found := 0.0, false
	for i := range atk.ActivatedAbilities {
		r := &atk.ActivatedAbilities[i]
		if r.Purpose == nil || r.Purpose.Saves != nil || !r.Purpose.Declares("survive") || r.TapCost {
			continue
		}
		if r.ManaCost != "" || (r.ChargedManaCost != nil && *r.ChargedManaCost != "") {
			continue
		}
		cp := *r
		cp.SacrificeLabel = ""
		if !rowCostsOnlyManaAndTaps(&cp) {
			continue
		}
		v := 0.0
		if r.SacrificeLabel != "" {
			c, ok := p.cheapestFodder(st, atk, r)
			if !ok {
				continue
			}
			v = c
		}
		if !found || v < best {
			best, found = v, true
		}
	}
	return best, found
}

// cheapestFodder is the least tradeKillBase among the permanents atk's
// controller can sacrifice to row r of atk: r's sacrifice options when
// the view carries them, otherwise the controller's other creatures
// when the cost names a creature.
func (p *Policy) cheapestFodder(st *state, atk *protocol.CardView, r *protocol.ActivatedAbilityView) (float64, bool) {
	var ids map[string]bool
	if r.SacrificeOptions != nil {
		if len(r.SacrificeOptions.Cards) < max(r.SacrificeOptions.Min, 1) {
			return 0, false
		}
		ids = map[string]bool{}
		for _, id := range r.SacrificeOptions.Cards {
			ids[id] = true
		}
	} else if !strings.Contains(strings.ToLower(r.SacrificeLabel), "creature") {
		return 0, false
	}
	best, found := 0.0, false
	for _, c := range st.bf {
		if c.InstanceID == atk.InstanceID || c.Controller != atk.Controller {
			continue
		}
		if ids != nil {
			if !ids[c.InstanceID] {
				continue
			}
		} else if !isCreature(c) {
			continue
		}
		v := p.tradeKillBase(st, c)
		if !found || v < best {
			best, found = v, true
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
