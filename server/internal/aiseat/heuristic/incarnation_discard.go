package heuristic

import (
	"fmt"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// incarnation_discard.go is #8057's Config.IncarnationDiscardKill: an
// incarnation in hand whose team keyword turns this turn's attack lethal
// goes to the graveyard through a discard outlet on the bot's board,
// rather than being cast as a summoning-sick body.
//
// Brawn says "as long as this card is in your graveyard and you control a
// Forest, creatures you control have trample" (GraveyardTeamWith "forest",
// GraveyardTeamKeyword "trample"). Its cast price, the turn plan and the
// lethal search never asked what it does from the graveyard. In
// judged-eba0d739-1995-s3 the bot had about 45 power against a seat on 24
// with three blockers that soak 12, Wonderscape Sage untapped, and Brawn
// in hand. It cast Brawn as a 3/3; returning a basic land to the Sage and
// discarding Brawn gives the team trample and puts 33 through.
//
// With the switch on, in the bot's own precombat main phase with the
// stack empty, when no kill line is found (lethal_search.go):
//
//   - an incarnation is live when it is in the bot's hand, implemented,
//     declares its keyword, no card of its name is in the bot's graveyard,
//     and the bot controls a land of its type;
//   - it makes a kill when the whole team given its keyword is lethal on
//     some opponent (teamLethal) and the team as it stands is not;
//   - an outlet is an activated row on the bot's board that declares a
//     discard (Discards, a rummage's DrawsIfDiscards, or
//     DiscardsUnlessNonbasic with a land returned that has no nonbasic
//     land type and is not the last land of the incarnation's type). A
//     creature the row taps is left out of the attack it counts.
//
// The bot activates the outlet whose cost returns the cheapest land: a
// basic before a nonbasic, a tapped one before an untapped one. Its discard then throws the
// incarnation: while one makes a kill, the hand keeps it at nothing
// (handKeepValue), the free discard #7242 names. Off (the baseline and
// the arena's `heuristic-without:IncarnationDiscardKill`) the outlet and
// the incarnation are priced as before.

// liveIncarnation reports whether hand card c works from the bot's
// graveyard once it is there, and returns the keyword it gives.
func (st *state) liveIncarnation(c *protocol.CardView) (string, bool) {
	if c == nil || c.Unimplemented || c.Purpose == nil || c.Purpose.GraveyardTeamWith == "" ||
		c.Purpose.GraveyardTeamKeyword == "" || st.seat == nil || c.Owner != st.me {
		return "", false
	}
	if slices.ContainsFunc(st.seat.Graveyard.Cards, func(g protocol.CardView) bool { return g.Name == c.Name }) {
		return "", false
	}
	if st.landsOfType(c.Purpose.GraveyardTeamWith, "") == 0 {
		return "", false
	}
	return c.Purpose.GraveyardTeamKeyword, true
}

// landsOfType counts the lands the bot controls with land type sub, but
// the one with instance ID skip.
func (st *state) landsOfType(sub, skip string) int {
	n := 0
	for _, l := range st.bf {
		if l.Controller == st.me && l.InstanceID != skip && isLand(l) && hasSubtypeWord(l, sub) {
			n++
		}
	}
	return n
}

// incarnationKills reports whether hand card c is a live incarnation whose
// keyword makes this turn's attack lethal: the bot's turn, before combat,
// some opponent the team kills with the keyword and not without it. tapped
// is a creature left out of the attack (the outlet the row taps).
func (p *Policy) incarnationKills(st *state, c *protocol.CardView, tapped string) bool {
	if !p.cfg.IncarnationDiscardKill || !st.myTurn || st.step != "precombat_main" || st.view == nil {
		return false
	}
	kw, ok := st.liveIncarnation(c)
	if !ok {
		return false
	}
	pump := &protocol.PumpView{Keywords: []string{kw}}
	for _, o := range st.opps {
		if o.Eliminated || o.Life <= 0 || o.CantLoseLife {
			continue
		}
		if p.teamLethalSkipping(st, o, pump, tapped) && !p.teamLethalSkipping(st, o, nil, tapped) {
			return true
		}
	}
	return false
}

// teamLethalSkipping is teamLethal with the creature skip tapped.
func (p *Policy) teamLethalSkipping(st *state, def *SeatEval, pump *protocol.PumpView, skip string) bool {
	idx := -1
	if skip != "" {
		idx = slices.IndexFunc(st.view.Battlefield.Cards, func(b protocol.CardView) bool { return b.InstanceID == skip && !b.Tapped })
	}
	if idx < 0 {
		return p.teamLethal(st, def, pump, nil)
	}
	// The view is shared with the other seats: tap a copy of the
	// battlefield, not the card.
	orig := st.view
	view := *orig
	view.Battlefield.Cards = slices.Clone(orig.Battlefield.Cards)
	view.Battlefield.Cards[idx].Tapped = true
	st.view = &view
	defer func() { st.view = orig }()
	return p.teamLethal(st, def, pump, nil)
}

// incarnationOutlet is the outlet activation that puts a live incarnation
// whose keyword makes a kill into the graveyard, and whether there is one.
func (p *Policy) incarnationOutlet(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !p.cfg.IncarnationDiscardKill || !st.myTurn || !st.sorcerySpeed || st.step != "precombat_main" || st.seat == nil {
		return aiseat.Decision{}, false
	}
	var incs []*protocol.CardView
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if _, ok := st.liveIncarnation(c); ok {
			incs = append(incs, c)
		}
	}
	if len(incs) == 0 {
		return aiseat.Decision{}, false
	}
	best, bestCost := -1, 0
	var why string
	for i := range moves {
		m := moves[i]
		if m.Kind != legal.KindActivate {
			continue
		}
		ap := decode[activateParams](m.Params)
		src := st.bf[ap.SourceCardID]
		if src == nil || src.Controller != st.me {
			continue
		}
		row := activatedRow(src, ap.AbilityIndex)
		if row == nil || row.Purpose == nil || len(ap.DiscardIDs) > 0 {
			continue
		}
		pv := row.Purpose
		for _, inc := range incs {
			if !st.outletDiscards(pv, ap, inc) {
				continue
			}
			tapped := ""
			if row.TapCost && isCreature(src) {
				tapped = src.InstanceID
			}
			if !p.incarnationKills(st, inc, tapped) {
				continue
			}
			if cost := st.returnedLandCost(ap); best < 0 || cost < bestCost {
				best, bestCost = i, cost
				why = fmt.Sprintf("discard %s through %s: its %s makes the attack lethal", inc.Name, src.Name, inc.Purpose.GraveyardTeamKeyword)
			}
			break
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{Index: best, Reason: why}, true
}

// returnedLandCost orders the outlet options by the lands their cost
// returns: a basic land costs least, then one already tapped.
func (st *state) returnedLandCost(ap activateParams) int {
	n := 0
	for _, id := range ap.ReturnIDs {
		l := st.bf[id]
		if l == nil {
			continue
		}
		if !strings.Contains(l.TypeLine, "Basic") {
			n += 2
		}
		if !l.Tapped {
			n++
		}
	}
	return n
}

// outletDiscards reports whether a row declaring pv, activated with ap,
// has the bot discard a card while incarnation inc keeps its land.
func (st *state) outletDiscards(pv *protocol.PurposeView, ap activateParams, inc *protocol.CardView) bool {
	for _, id := range ap.ReturnIDs {
		if l := st.bf[id]; l != nil && isLand(l) && hasSubtypeWord(l, inc.Purpose.GraveyardTeamWith) &&
			st.landsOfType(inc.Purpose.GraveyardTeamWith, id) == 0 {
			// It returns the last land the incarnation needs.
			return false
		}
	}
	if pv.Discards > 0 || pv.DrawsIfDiscards && pv.Draws > 0 {
		return true
	}
	if pv.DiscardsUnlessNonbasic <= 0 || len(ap.ReturnIDs) == 0 {
		return false
	}
	for _, id := range ap.ReturnIDs {
		l := st.bf[id]
		if l == nil || !isLand(l) {
			return false
		}
		for t := range nonbasicLandTypes {
			if hasSubtype(l.TypeLine, t) {
				return false
			}
		}
	}
	return true
}
