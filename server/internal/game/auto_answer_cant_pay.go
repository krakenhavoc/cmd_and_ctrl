package game

import "github.com/google/uuid"

// auto_answer_cant_pay.go — a pay-unless its chooser can't pay is not
// asked (#6804, ADR 0127's 2026-12-22 amendment).
//
// "Pay {1}?" with every land tapped has one answer: a player can't pay a
// cost without the resources to pay it fully (CR 118.3), and "[do
// something] unless you pay" then does the something (CR 118.12a). The
// room gives that answer for them, through ADR 0127's machinery: a commit
// of its own, a free undo that asks the prompt by hand, and a log line
// marked "(automatic)".
//
// The test is a proof, not the payment planner's opinion. A player may
// activate mana abilities while a payment is asked for (CR 605.3a),
// including ones the auto-tapper never plans: a sacrifice outlet, a
// Signet, a Spirit Guide in hand. So the prompt is skipped only when the
// mana that player could possibly have is counted and is short.
//
// An energy payment (ADR 0129 §3) is read here too (#7486): its counters
// are a number no ability adds mid-payment, so a player holding fewer than
// it asks for is declined the same way. So is a life payment, alone or
// beside mana (#9049), when no mana ability the player has could raise
// their life or lift what stops them losing it. Every other non-mana
// payment (a sacrifice, a discard) is still asked.
//
// A source whose output is computed, such as Everflowing Chalice's "{C}
// for each charge counter", is counted by what it would add now, so one
// that adds nothing now is no mana rather than an unknown (#7773).

// autoAnswerCantPay is the rule an unpayable pay-unless is answered with:
// decline. It is read from the board, not filed under a key, so it is
// never Valid and set_auto_answers cannot set it.
const autoAnswerCantPay AutoAnswer = "cant_pay"

// AutoAnswerCallCantPay is Event.Call for that answer: the player didn't
// pay because they couldn't.
const AutoAnswerCallCantPay = "cant_pay"

// cantPayPromptLocked reports whether c is a pay-unless the room declines
// because its chooser can't possibly pay it. The chooser is a human seat
// still in the game that no one else controls (ADR 0167 §4), no loop
// notice is up (ADR 0127 §7), and the prompt is not asked by hand. A seat
// that owes another answer than a pay-unless or a yes/no is asked, since
// that answer may be the colour of mana on its way. Caller must hold g.mu.
func (g *Game) cantPayPromptLocked(c *PendingChoice) bool {
	if c == nil || c.Kind != PendingChoicePayUnless || c.AskedByHand != "" || g.LoopNotice != nil {
		return false
	}
	p := g.playerByIDLocked(c.Chooser)
	if p == nil || p.Eliminated || p.IsBot || g.ControllerOfPlayerLocked(p.ID) != p.ID {
		return false
	}
	f := payUnlessFrameOf(c)
	if f == nil || !f.tap.Empty() ||
		(f.action != nil && f.action.Kind != PayActionEnergy && f.action.Kind != PayActionLife) {
		return false
	}
	for _, o := range g.PendingChoices {
		if o != nil && o.Chooser == p.ID && o.Kind != PendingChoicePayUnless && o.Kind != PendingChoiceConfirm {
			return false
		}
	}
	life := c.LifeCost
	if f.action != nil && f.action.Kind == PayActionLife {
		life += f.action.Count
	}
	if g.provablyShortOfLifeLocked(p, life, c.ID) {
		return true
	}
	if f.action != nil && f.action.Kind == PayActionLife {
		return false
	}
	if f.action != nil {
		// #7486: energy is an exact count that no mana ability adds, so
		// a player with fewer counters than the payment provably can't
		// pay it (CR 107.14, CR 118.3).
		return !g.energyPaymentPayableLocked(p.ID, f.action)
	}
	return g.provablyShortOfManaLocked(p, f.cost)
}

// provablyShortOfLifeLocked reports whether p can't pay `life` life as
// part of the payment `choice` asks for, and nothing they may still do
// before answering could change that (#9049; CR 119.4, CR 119.8). Two
// things could: a mana ability (mayGainLifeForPaymentLocked), and another
// prompt that is open, whose answer may gain them life. Caller must hold
// g.mu.
func (g *Game) provablyShortOfLifeLocked(p *Player, life int, choice uuid.UUID) bool {
	if g.CanPayLifeLocked(p, life) {
		return false
	}
	for _, o := range g.PendingChoices {
		if o != nil && o.ID != choice {
			return false
		}
	}
	return !g.mayGainLifeForPaymentLocked(p)
}

// mayGainLifeForPaymentLocked reports whether a mana ability p might
// activate while a payment is asked for (CR 605.3a) could leave them able
// to pay life they can't pay now, or can't be read (manaRowMayFreeLife).
// A tapped source's rows count only when they could be activated anyway.
// One a player has themselves (Channel) pays life for mana and gives none
// back. Caller must hold g.mu.
func (g *Game) mayGainLifeForPaymentLocked(p *Player) bool {
	for _, pile := range []struct {
		zone  *Zone
		where ZoneKind
	}{{p.Hand, ZoneHand}, {p.Graveyard, ZoneGraveyard}} {
		if pile.zone == nil {
			continue
		}
		for i := range pile.zone.Cards {
			for _, ab := range ManaAbilitiesOf(&pile.zone.Cards[i]) {
				if ManaAbilityFunctionsFromZone(ab, pile.where) && manaRowMayFreeLife(&ab) {
					return true
				}
			}
		}
	}
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != p.ID && !g.MayReachManaAcrossLocked(p.ID, *c) {
			continue
		}
		if MayMakeManaUnautomatedOf(c) {
			return true
		}
		rows, _ := ManaAbilitiesWithOriginsOf(c)
		for j := range rows {
			ab := &rows[j]
			if ManaAbilityFunctionsFromZone(*ab, ZoneBattlefield) && !g.manaSourceTappedOut(c, ab) &&
				!g.manaTapBlockedBySicknessLocked(c, ab, p.ID) && manaRowMayFreeLife(ab) {
				return true
			}
		}
	}
	return false
}

// manaRowMayFreeLife reports whether activating ab could leave its
// activator able to pay life they couldn't before. It may gain them life:
// it says so, its rider can't be read, or it deals them damage, which a
// replacement can turn into life. Or its cost may move a permanent or its
// counters, and with it the Platinum Emperion that stops them paying.
func manaRowMayFreeLife(ab *ManaAbilityShape) bool {
	return (ab.Rider != nil && !ab.riderDeclared()) || ab.PreRider != nil ||
		ab.RiderSelfLifeGain > 0 || ab.RiderGainLifeX || ab.RiderSelfDamage > 0 ||
		ab.SacrificeCost || ab.SacrificeOther != nil || ab.ExilePermanents != nil || ab.ExileSelf || ab.ReturnSelf ||
		ab.RemoveCounters != nil || ab.AddCounter != nil || len(ab.Either) > 0 || ab.RiderSacrificeWhenOutOf != ""
}

// provablyShortOfManaLocked reports whether p has less mana than cost
// charges, counting everything they could possibly make: each token
// floating, whatever it may be spent on, and the most each untapped
// source could add. It answers false, "can't tell", for a cost that isn't
// a fixed amount of mana and whenever any mana ability p might activate
// is one the count doesn't cover (possibleManaLocked). A colour p can't
// make is not counted as short either. Caller must hold g.mu.
func (g *Game) provablyShortOfManaLocked(p *Player, cost ParsedCost) bool {
	if cost.XSlots != 0 || cost.VarSlots != 0 || cost.LandDrops != 0 ||
		g.LifeGrantedCostForEffect(p.ID, cost).PhyrexianSymbols() > 0 {
		return false
	}
	need := cost.totalManaWithX(0)
	// Total, not len: the pool holds equal mana as one counted run.
	floating := p.ManaPool.Total()
	if floating >= need {
		return false
	}
	most, known := g.possibleManaLocked(p)
	return known && floating+most < need
}

// possibleManaLocked is the most mana p's untapped sources could add, and
// whether that is known. A source is counted when its ability is one the
// auto-tapper plans and costs {T}, so it is used once. Any other mana
// ability p might activate makes the answer unknown: one that owes mana
// or a choice (a Signet, a sacrifice outlet), one with no {T}, one in the
// hand or graveyard, one of another player's permanents, one a player or
// emblem has, and one the catalog hasn't automated. So does anything that
// changes how much a counted source adds. Caller must hold g.mu.
func (g *Game) possibleManaLocked(p *Player) (most int, known bool) {
	if len(g.PlayerManaAbilitiesLocked(p.ID)) > 0 {
		return 0, false
	}
	for _, pile := range []struct {
		zone  *Zone
		where ZoneKind
	}{{p.Hand, ZoneHand}, {p.Graveyard, ZoneGraveyard}} {
		if pile.zone == nil {
			continue
		}
		for i := range pile.zone.Cards {
			for _, ab := range ManaAbilitiesOf(&pile.zone.Cards[i]) {
				if ManaAbilityFunctionsFromZone(ab, pile.where) {
					return 0, false
				}
			}
		}
	}
	if g.Battlefield == nil {
		return 0, true
	}
	type rowID struct {
		card uuid.UUID
		ref  string
	}
	planned := map[rowID]int{}
	for _, s := range gatherTapSources(g, p.ID, nil, 0) {
		id := rowID{s.CardID, s.Ref}
		planned[id] = max(planned[id], len(s.Slots))
	}
	foreignUnautomated := false
	tapsForNothing := false
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != p.ID {
			if g.MayReachManaAcrossLocked(p.ID, *c) {
				return 0, false
			}
			foreignUnautomated = foreignUnautomated || MayMakeManaUnautomatedOf(c)
			continue
		}
		if MayMakeManaUnautomatedOf(c) {
			return 0, false
		}
		rows, origins := ManaAbilitiesWithOriginsOf(c)
		best := 0
		for j := range rows {
			ab := &rows[j]
			if !ManaAbilityFunctionsFromZone(*ab, ZoneBattlefield) ||
				g.manaSourceTappedOut(c, ab) || g.manaTapBlockedBySicknessLocked(c, ab, p.ID) {
				continue
			}
			n, ok := planned[rowID{c.InstanceID, origins.At(j).Ref}]
			if !ok && ab.TapCost && g.computedManaAddsNothingLocked(p.ID, c.InstanceID, ab) {
				// An Everflowing Chalice with no charge counters: the
				// auto-tapper plans nothing for it because it adds
				// nothing, so it counts as no mana. Tapping it still
				// taps a permanent for mana, which a Kinnan-style
				// trigger reads (below).
				tapsForNothing = true
				continue
			}
			if !ok || !ab.TapCost {
				return 0, false
			}
			best = max(best, n)
		}
		most += best
	}
	// Mana Reflection, Mana Flare, or a card the catalog hasn't automated
	// that might be one: a source p does have may add more than it says.
	// A replacement that only recolours mana or makes less of it
	// (Damping Sphere, Hall of Gemstone) leaves the count exact (#7794).
	if (most > 0 || tapsForNothing) && (foreignUnautomated || g.manaRaisingReplacementsExistLocked() || g.manaTriggersExistLocked()) {
		return 0, false
	}
	return most, true
}

// computedManaAddsNothingLocked reports whether ab, a mana ability of
// cardID with a computed output (ProducedFunc only: not a derivation,
// and not an output that turns on its payment), would add no mana if
// p activated it now, read through manaAbilitySlotsLocked, the reader
// the activation and the auto-tapper share. False whenever the slots
// can't be read. Caller must hold g.mu.
func (g *Game) computedManaAddsNothingLocked(p, cardID uuid.UUID, ab *ManaAbilityShape) bool {
	if ab.ProducedFunc == nil || ab.DerivedMatch != nil || ab.ProducedForPaid != nil {
		return false
	}
	slots, err := manaAbilitySlotsLocked(g, p, cardID, ab, PaidCost{})
	if err != nil {
		return false
	}
	for _, s := range slots {
		if len(s.Options) > 0 {
			return false
		}
	}
	return true
}
