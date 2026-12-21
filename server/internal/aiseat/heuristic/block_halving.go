package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_halving.go is Config.BlockHalvingHits (#6791): an attacker whose
// hit halves the bot's life.
//
// Judged window judged-3b1af09b-2088-s1: the bot on 14, a token copy of
// Shredder, Shadow Master (5/5) attacking it, and Omnath, Locus of Rage
// (5/5) untapped. Shredder's "whenever it deals combat damage to a
// player, that player loses half their life, rounded up" takes 14 to 9
// and then to 4. The block read only the 5 damage: 9 left was above
// BlockChumpLife, so the even trade with Omnath was priced as a trade
// and the bot took the hit. The judge blocked.
//
// The catalog declares such a row as Fires "combat_damage_to_player"
// with HalvesLife. With the switch on, decideBlock counts each declared
// attacker that connects with the blocks already made: after the
// combat's damage, each halves what is left, rounded up, one after
// another (the triggers resolve one at a time). That loss is what the
// combat takes, for the desperate test and the life curve, and a block
// that stops such an attacker's damage outright saves its halving as
// well as its damage. A blocked trampler still connects, so its halving
// is not saved.

// halving is the combat's damage and its declared halving hits.
type halving struct {
	life, dmg int
	// halvers is the attackers that halve, by instance ID, and n how
	// many of them connect with the blocks already made.
	halvers map[string]bool
	n       int
}

// halvingHits reads incoming's halving attackers when Config.BlockHalvingHits;
// with it off, or none, the loss is the damage alone.
func (p *Policy) halvingHits(st *state, incoming map[string]*protocol.CardView, life, dmg int) halving {
	h := halving{life: life, dmg: dmg}
	if !p.cfg.BlockHalvingHits {
		return h
	}
	for id, c := range incoming {
		if !halvesLife(c) {
			continue
		}
		if h.halvers == nil {
			h.halvers = map[string]bool{}
		}
		h.halvers[id] = true
		if connects(c, blockersOn(st, id)) > 0 {
			h.n++
		}
	}
	return h
}

// halvesLife reports whether c carries a declared "deals combat damage
// to a player, that player loses half their life" row.
func halvesLife(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "combat_damage_to_player" && r.Purpose.HalvesLife {
			return true
		}
	}
	return false
}

// loss is the life the combat takes with less damage and fewer
// connecting halvers than h has: the damage, then each halving of what
// is left, rounded up.
func (h halving) loss(lessDmg, lessHalvers int) int {
	left := h.life - (h.dmg - lessDmg)
	for k := 0; k < h.n-lessHalvers && left > 0; k++ {
		left -= (left + 1) / 2
	}
	return h.life - left
}

// saved is what a block of atk by gang, where have blocked it before,
// saves: its damage, and its halving when the block stops a halving
// attacker that connected outright.
func (h halving) saved(atk *protocol.CardView, have, gang []*protocol.CardView, dmg int) int {
	if dmg <= 0 || !h.halvers[atk.InstanceID] || connects(atk, have) <= 0 || connects(atk, gang) > 0 {
		return dmg
	}
	return h.loss(0, 0) - h.loss(dmg, 1)
}
