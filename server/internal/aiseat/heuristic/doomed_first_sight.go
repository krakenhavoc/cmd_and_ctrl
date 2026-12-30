package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// doomed_first_sight.go is #7372 (#3615 data38): Config.DoomedAtFirstSight.
//
// SacrificeDyingAnyway (sacrifice.go, ADR 0126 §7) lets a sacrifice of
// a permanent the bot is about to lose clear LeftoverThreshold: it
// spends nothing the bot would keep. That premise holds for what the
// bot had when the doom arrived. It does not hold for a token the bot
// makes in response, when each sacrifice makes the next one: on
// blc-squirreled-away (seed 940003 B, turn 8) Calamity of Cinders was on
// the stack, and every Squirrel sacrificed to Woe Strider made a
// Treasure (Pitiless Plunderer) and with it a new Squirrel (Chatterfang,
// Squirrel General). The new Squirrel was doomed too, so it took the
// same bar, and the bot activated Woe Strider 118 times in one window,
// until the game's wall clock ran out. Nothing on the board bounded it.
//
// So the policy remembers, per seat and stack item, the permanents the
// seat controlled when it first saw the item. A sacrificed permanent
// keeps the bar only when one of the items that dooms it (an
// opponent's item that targets it, a spell whose declared sweep takes
// it) was seen while the permanent was already there. The sixteen
// Squirrels on the battlefield when Calamity of Cinders was cast still
// go to Woe Strider; the ones their Treasures make do not. A creature
// losing its combat has no stack item and is not read here. The
// sacrifice keeps its price; only the leftover bar is withheld, so a
// sacrifice worth InstantThreshold on its own is still made.

// doomWitnessKey names one stack item as one seat saw it.
func doomWitnessKey(seat, item string) string { return seat + "|" + item }

// noteDoomWitness records, for each stack item the policy has not seen
// before, the permanents the seat controls now, and forgets the items
// that have left the stack.
func (p *Policy) noteDoomWitness(st *state) {
	if !p.cfg.DoomedAtFirstSight || st.view == nil {
		return
	}
	live := map[string]bool{}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		k := doomWitnessKey(st.me, it.ID)
		live[k] = true
		if _, ok := p.doomWitness[k]; ok {
			continue
		}
		mine := map[string]bool{}
		for _, c := range st.bfCards() {
			id := c.InstanceID
			if c.Controller == st.me {
				mine[id] = true
			}
		}
		if p.doomWitness == nil {
			p.doomWitness = map[string]map[string]bool{}
		}
		p.doomWitness[k] = mine
	}
	prefix := st.me + "|"
	for k := range p.doomWitness {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix && !live[k] {
			delete(p.doomWitness, k)
		}
	}
}

// doomedAtFirstSight reports whether every permanent in ids was already
// the bot's when an item that dooms it was first seen. A permanent no
// stack item dooms (one losing its combat) passes.
func (p *Policy) doomedAtFirstSight(st *state, ids []string) bool {
	if !p.cfg.DoomedAtFirstSight || st.view == nil {
		return true
	}
	for _, id := range ids {
		c := st.bf[id]
		if c == nil {
			continue
		}
		dooming, seen := false, false
		for i := range st.view.StackItems {
			it := &st.view.StackItems[i]
			if !st.itemDooms(it, c) {
				continue
			}
			dooming = true
			w, ok := p.doomWitness[doomWitnessKey(st.me, it.ID)]
			if !ok || w[id] {
				seen = true
				break
			}
		}
		if dooming && !seen {
			return false
		}
	}
	return true
}

// itemDooms reports whether stack item it is one of the threats
// dyingAnyway reads for permanent c: an opponent's item that targets
// it, or a spell whose declared sweep removes some of it.
func (st *state) itemDooms(it *protocol.StackItemView, c *protocol.CardView) bool {
	// #7855, #9176 (doom_ward.go): one a trigger above it counters, or may.
	if st.itemDoomWaits(it) {
		return false
	}
	if st.opposingThreat(it) {
		for _, t := range it.Targets {
			if t.ID == c.InstanceID {
				return true
			}
		}
	}
	if sw := st.triggerSweep(it); sw != nil {
		return st.sweepRemoves(c, sw, it.Controller, it.XValue) > 0
	}
	if it.Kind != "spell" {
		return false
	}
	card := st.stack[it.SourceCardID]
	if card == nil {
		return false
	}
	for _, pv := range stackItemPurposes(card, it) {
		if pv.Sweep != nil && st.sweepRemoves(c, pv.Sweep, it.Controller, it.XValue) > 0 {
			return true
		}
	}
	return false
}
