package heuristic

import (
	"cmp"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// reanimation_setup.go is Config.ReanimationWaitsForSetup (#8549, ADR 0247
// amendment 6): a reanimation spell and the card that fills the graveyard
// for it are priced as one plan.
//
// A reanimation cast was priced by the best target in the graveyards now,
// and nothing weighed that against what the same spell returns once the bot
// has put its own bomb there. In bot194's seed 19400007 the bot held Buried
// Alive and flashed Unburial Rites back on Birds of Paradise. The other half
// was as blind: a search into the graveyard is SelfMillWeight a card, so
// Entomb was worth less than passing with Reanimate beside it.
//
// The bot knows its own decklist (ADR 0247 §1), so it knows which creatures
// the library still holds. The list now carries the printed body of each
// creature one of the deck's own spells could return, and which spells
// (aiseat.DeckCard.ReturnedBy), so Persist never waits for a legendary one.
// With the switch on:
//
//   - the reanimation is charged what the best creature an enabler can set
//     up is worth over its target. An enabler is one the bot can use now: a
//     card in hand whose cast is legal and that searches a card into the
//     graveyard, or a discard outlet on its battlefield and a creature in
//     hand;
//   - the enabler's cast is credited what it adds to the best creature a
//     reanimation spell the bot can cast next turn could already return.
//
// The set-up creature counts in full when the open mana pays for both now,
// and at handTurnDiscount when the spell waits for the next turn. Nothing
// further ahead is read. A target worth playing now still wins. The other
// reanimation spells in hand take the best creatures first.
//
// The body is the printed one: an enters trigger is not on the list, so a
// Gray Merchant in the library is a 2/4. The target on offer is priced with
// its triggers, which errs toward casting now.
//
// Off (BaselineConfig, and the arena's
// `heuristic-without:ReanimationWaitsForSetup`) both are priced as before.

// setupDiscount is what a creature is worth when `setup` mana puts it into
// the graveyard now and `spell` mana returns it: in full when the open mana
// pays for both, a turn later otherwise.
func (st *state) setupDiscount(setup, spell int) float64 {
	if st.openManaOf(st.me) >= setup+spell {
		return 1
	}
	return handTurnDiscount
}

// libraryReturns is the worth of each creature the bot's library is
// expected to hold that its reanimation spell c could return, best first.
func (p *Policy) libraryReturns(st *state, c *protocol.CardView) []float64 {
	if st.ownLib == nil || st.seat == nil {
		return nil
	}
	var out []float64
	for i := range st.ownLib.creatures {
		d := &st.ownLib.creatures[i]
		if !slices.Contains(d.ReturnedBy, c.Name) || c.Purpose.LosesLifeTargetManaValue && d.ManaValue >= st.seat.Life {
			continue
		}
		v := st.w.CreatureValue(&protocol.CardView{Name: d.Name, TypeLine: "Creature", Power: d.Power, Toughness: d.Toughness, Abilities: d.Keywords})
		for n := 0; n < d.Count; n++ {
			out = append(out, v)
		}
	}
	slices.SortFunc(out, func(a, b float64) int { return cmp.Compare(b, a) })
	return out
}

// reanimationWaitCost is what casting reanimation spell c now, as cp names
// it, gives up against setting up a better target first.
func (p *Policy) reanimationWaitCost(st *state, c *protocol.CardView, cp castParams) float64 {
	if !p.cfg.ReanimationWaitsForSetup || c == nil || c.Owner != st.me || !reanimates(c) || st.seat == nil {
		return 0
	}
	now, aimed := 0.0, false
	for _, t := range cp.Targets {
		if g := st.graveyard[t.ID]; g != nil {
			now, aimed = max(now, p.returnedPermanentValue(st, g)), true
		}
	}
	if !aimed {
		return 0
	}
	spell := manaValue(c.ManaCost, 0)
	for i := range c.AlternativeCosts {
		if a := &c.AlternativeCosts[i]; a.Key == cp.AlternativeCost {
			spell = manaValue(a.ManaCost, 0)
		}
	}
	others := 0
	for _, h := range st.seatHand() {
		if h.InstanceID != c.InstanceID && p.reanimationCastable(st, &h) {
			others++
		}
	}
	var library []float64
	read := false
	best := 0.0
	for _, m := range st.landChoices {
		switch m.Kind {
		case legal.KindCast:
			e := st.mine[decode[castParams](m.Params).InstanceID]
			if e == nil || e.InstanceID == c.InstanceID || e.Purpose == nil || e.Purpose.SelfMillTutor <= others {
				continue
			}
			if !read {
				library, read = p.libraryReturns(st, c), true
			}
			if others < len(library) {
				best = max(best, st.setupDiscount(manaValue(e.ManaCost, 0), spell)*library[others])
			}
		case legal.KindActivate:
			ap := decode[activateParams](m.Params)
			if len(ap.DiscardIDs) != 1 || others > 0 || st.exilesDiscards() == exilesDiscardAlways {
				continue
			}
			b := st.mine[ap.DiscardIDs[0]]
			if b == nil || !isCreature(b) || b.LeavesGraveyard || !st.returnedFromHandBy(b, c) {
				continue
			}
			setup := 0
			if m.Cost != nil {
				setup = manaValue(m.Cost.Mana, 0)
			}
			best = max(best, st.setupDiscount(setup, spell)*p.returnedPermanentValue(st, b)-st.w.Hand)
		}
	}
	return max(best-now, 0)
}

// returnedFromHandBy reports whether spell c could return hand card b once
// it is discarded (the seat's hand_from_graveyard).
func (st *state) returnedFromHandBy(b, c *protocol.CardView) bool {
	for i := range st.seat.HandFromGraveyard {
		if u := &st.seat.HandFromGraveyard[i]; u.Card == b.InstanceID {
			return slices.Contains(u.ReturnedBy, c.InstanceID)
		}
	}
	return false
}

// reanimationCastable reports whether h is a targeted reanimation in the
// bot's hand that its mana can cast by its next turn.
func (p *Policy) reanimationCastable(st *state, h *protocol.CardView) bool {
	return reanimates(h) && st.reanimationReady(p.cfg, h.InstanceID) != nil
}

// reanimationSetupGain is what casting c, a card that searches a card into
// the bot's graveyard, adds to a reanimation spell the bot could cast by
// its next turn, over the flat SelfMillWeight price it already has.
func (p *Policy) reanimationSetupGain(st *state, c *protocol.CardView) float64 {
	if !p.cfg.ReanimationWaitsForSetup || c == nil || c.Owner != st.me || c.Purpose == nil || c.Purpose.SelfMillTutor <= 0 || st.seat == nil {
		return 0
	}
	setup := manaValue(c.ManaCost, 0)
	best := 0.0
	try := func(r *protocol.CardView, spell int, now *protocol.LegalTargetsView) {
		library := p.libraryReturns(st, r)
		if len(library) == 0 {
			return
		}
		have := 0.0
		if now != nil {
			have = st.bestReturnable(now)
		}
		best = max(best, st.setupDiscount(setup, spell)*library[0]-have)
	}
	for _, h := range st.seatHand() {
		if h.InstanceID != c.InstanceID && p.reanimationCastable(st, &h) {
			try(&h, manaValue(h.ManaCost, 0), h.LegalTargets)
		}
	}
	for i := range st.seat.Graveyard.Cards {
		g := &st.seat.Graveyard.Cards[i]
		if g.Owner != st.me || !reanimates(g) {
			continue
		}
		for j := range g.AlternativeCosts {
			a := &g.AlternativeCosts[j]
			if mv := manaValue(a.ManaCost, 0); a.ManaCost != "" && mv <= st.manaSources() {
				now := a.LegalTargets
				if now == nil {
					now = g.LegalTargets
				}
				try(g, mv, now)
			}
		}
	}
	flat := st.w.Hand * p.cfg.SelfMillWeight * float64(c.Purpose.SelfMillTutor)
	return max(best-flat, 0)
}
