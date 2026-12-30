package heuristic

import (
	"math"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// returned_card.go is Config.PriceReturnedCards (#6699): a graveyard card
// one of the bot's spells or abilities returns, or lets it cast, is priced
// by what the card does when it comes back.
//
// A graveyard card carried no purpose and no ability rows, so every such
// pick was its body or its mana value. Metamorphosis Fanatic took back
// Massacre Wurm over the Gray Merchant whose drain won the game
// (judged-50d1e18c-2395-s0), and Diluvian Primordial cast Preordain over
// Fact or Fiction (judged-26f227cd-1585-s2). Both fields now ride every
// face-up graveyard card, and the clause declares where the pick goes:
//
//	reanimates                 the permanent it becomes, with its enters
//	                           effect, its engine's yield and its drain
//	to_hand                    a cast of it, discounted for each turn the
//	                           bot's mana is short of it
//	returns_within_experience  the first while its mana value is within
//	                           the bot's experience counters, else the
//	                           second (Meren)
//	casts_free                 what the spell does, cast now
//	casts_this_turn            the same, if the bot can pay for it now

// handTurnDiscount is what each turn a card in hand waits for its mana
// leaves of its price.
const handTurnDiscount = 0.6

// returnedCardValue is the price of graveyard card id picked for a clause
// that declares e. False with the switch off, for a clause that says
// nothing of where the card goes, or for a card the view does not show in
// a graveyard.
func (p *Policy) returnedCardValue(st *state, id string, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceReturnedCards || e == nil {
		return 0, false
	}
	c := st.graveyard[id]
	if c == nil {
		return 0, false
	}
	switch {
	case e.Reanimates:
		if p.cfg.ReanimateLeavesWithOwner && p.ownerDiesThisTurn(st, c) {
			// #7022 (owner_leaves.go): it leaves the game with its owner.
			return 0, true
		}
		return p.returnedPermanentValue(st, c), true
	case e.ReturnsWithinExperience:
		if st.seat != nil && manaValue(c.ManaCost, 0) <= st.seat.Counters["experience"] {
			return p.returnedPermanentValue(st, c), true
		}
		return p.returnedToHandValue(st, c), true
	case e.ToHand:
		return p.returnedToHandValue(st, c), true
	case e.CastsFree:
		return p.castFromGraveyardValue(st, c), true
	case e.CastsThisTurn:
		if manaValue(c.ManaCost, 0) > st.openManaOf(st.me)+p.landDropManaToCome(st) {
			return 0, true
		}
		return p.castFromGraveyardValue(st, c), true
	}
	return 0, false
}

// landDropManaToCome is the mana the bot's land drop still adds this turn
// (Config.CastPickCountsLandDrop, #6764): one while it is the bot's own turn
// before the end step, it has a land drop left and its hand holds a land not
// known to enter tapped. A land whose entry the view does not settle counts:
// Vault of Champions "enters tapped unless you have two or more opponents",
// and the pick costs nothing to aim at a card one mana casts.
//
// judged-7a537e1e-1454-s2: every source tapped and the Vault in hand, no
// card was castable, so all nine were priced 0 and Dire Fleet Daredevil
// exiled a three-mana Stroke of Midnight over Lightning Bolt.
func (p *Policy) landDropManaToCome(st *state) int {
	if !p.cfg.CastPickCountsLandDrop || !st.myTurn || st.view.Turn.Phase == "ending" || st.landDropsLeft() == 0 {
		return 0
	}
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) && p.landEntry(st, &hand[i]) != "tapped" {
			return 1
		}
	}
	return 0
}

// returnedBody is c as it enters with no mana spent: the size a `*` counts
// (Purpose.SizeCounts), and the counters it enters with at X = 0. The view
// is not touched.
func (st *state) returnedBody(c *protocol.CardView) *protocol.CardView {
	if c.Purpose == nil || !isCreature(c) || (c.Purpose.SizeCounts == "" && c.Purpose.EntryCounters == nil) {
		return c
	}
	body := *c
	if kind := c.Purpose.SizeCounts; kind != "" {
		n := st.sizeCount(c, kind)
		body.Power = n
		if c.Toughness == 0 {
			// #8451: a printed toughness (Necrogoyf's 4) stays.
			body.Toughness = n
		}
	}
	if c.Purpose.EntryCounters != nil {
		for _, ec := range *c.Purpose.EntryCounters {
			switch {
			case ec.AmountIsX:
			case ec.Kind == "+1/+1":
				body.Power += ec.Amount
				body.Toughness += ec.Amount
			case ec.Kind == "-1/-1":
				body.Power -= ec.Amount
				body.Toughness -= ec.Amount
			}
		}
	}
	return &body
}

// sizeCount is the size of c, about to enter, by Purpose.SizeCounts' kind.
func (st *state) sizeCount(c *protocol.CardView, kind string) int {
	n := 0
	if kind == "hand" {
		// #7617: the cards in my hand, without c, which has left it.
		for i := range st.seatHand() {
			if st.seatHand()[i].InstanceID != c.InstanceID {
				n++
			}
		}
		return n
	}
	if kind == "graveyard_creature" {
		// #7730: the creature cards in my graveyard, without c, which
		// has left it once it is on the battlefield.
		for _, g := range st.myGraveyardCards() {
			if g.InstanceID != c.InstanceID && isCreature(g) {
				n++
			}
		}
		return n
	}
	if kind == "land_and_graveyard_land" {
		// #8292: my lands and the land cards in my graveyard (Multani,
		// Yavimaya's Avatar).
		for _, b := range st.bfCards() {
			if b.Controller == st.me && isLand(b) {
				n++
			}
		}
		for _, g := range st.myGraveyardCards() {
			if isLand(g) {
				n++
			}
		}
		return n
	}
	if kind == "all_graveyards_creature" {
		// #6699: every player's, again without c (Lhurgoyf, Mortivore).
		for id, g := range st.graveyard {
			if id != c.InstanceID && isCreature(g) {
				n++
			}
		}
		return n
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me && isType(b, kind) {
			n++
		}
	}
	if isType(c, kind) {
		n++ // it counts itself
	}
	return n
}

// returnedPermanentValue is c put onto the battlefield under the bot's
// control: the body it has there, undiscounted (as reanimationValue prices
// it), and what a cast of it adds for its enters effect and its engine.
func (p *Policy) returnedPermanentValue(st *state, c *protocol.CardView) float64 {
	if isLand(c) {
		return st.cardValue(p.cfg, c) + p.returnedBounceLand(st, c)
	}
	body := p.planeswalkerBody(st.returnedBody(c))
	ps := cardPurpose(c)
	v := p.entersValue(st, c, ps) + p.enterRemovalValue(st, entersRemoves(c)) + p.enterDestroyValue(st, c)
	drain, _ := p.xDrainCastValue(st, c, 0)
	v += drain
	// #8333 (life_share_loss.go).
	share, _ := p.lifeShareLossValue(st, c, 1)
	v += share
	if isCreature(c) && body.Toughness <= 0 && c.Purpose != nil && (c.Purpose.EntryCounters != nil || c.Purpose.SizeCounts != "") {
		// It dies as it enters (CR 704.5f): Mikaeus, the Lunarch at X = 0.
		return v
	}
	v += st.w.permanentValue(body) + p.landingAbilityValue(st, c) + p.engineYieldValue(st, c) + p.landfallCastValue(st, c)
	if isCreature(c) {
		// #7071 (reanimate_blocker.go).
		v += p.reanimatedBlockerValue(st, body)
		// #6699 (return_surveil_kill.go): its surveil ping finishes a seat.
		v += p.surveilKillReturn(st, c)
		// #6699 (return_saver.go): Mother of Runes' protection.
		v += p.returnedSaverValue(st, c)
	}
	return v
}

// returnedToHandValue is c in the bot's hand: what a cast of it is worth,
// less for each turn the bot's mana is short of it after the next land.
func (p *Policy) returnedToHandValue(st *state, c *protocol.CardView) float64 {
	if isLand(c) {
		return st.cardValue(p.cfg, c)
	}
	v := p.resolvedValueFor(st, st.returnedBody(c), 0, cardPurpose(c), true, false)
	if isCreature(c) || isPermanentSpell(c) {
		drain, _ := p.xDrainCastValue(st, c, 0)
		v += drain + p.engineYieldValue(st, c)
	} else if !p.purposePriced(cardPurpose(c)) {
		v = st.cardValue(p.cfg, c)
		if p.cfg.ReturnRemovalToHand {
			v = max(v, p.removalInHandValue(st, c))
		}
	}
	if short := manaValue(c.ManaCost, 0) - (st.manaSources() + 1); short > 0 {
		v *= math.Pow(handTurnDiscount, float64(short))
	}
	// #7579 (castable_regrowth.go): less what it is worth where it is.
	v = st.regrowthGain(p.cfg, c, v)
	// A return is never worth less than nothing for the reanimation target
	// it takes (return_aftermath.go).
	return max(v-p.reanimationTargetLoss(st, c), min(v, 0))
}

// removalInHandValue is Config.ReturnRemovalToHand (#6699): a removal
// spell back in hand is worth the opponents' best creature it kills, less
// what it gives back for it (Pongify's 3/3 Ape), as a cast of it is.
// Flat, Eternal Witness left Pongify under a 7/7 for a Bane of Progress
// with nothing to destroy (judged-e713e487-1319-s2). Zero for a card that
// is no removal, or whose target is not a creature.
func (p *Policy) removalInHandValue(st *state, c *protocol.CardView) float64 {
	if !isRemovalSpell(c) || (c.TargetMode != "creature" && c.TargetMode != "any") {
		return 0
	}
	return p.bestOpposingRemoval(st, removalDamage(c.Purpose)) - st.removalReturnPrice(p.cfg, c)
}

// removalDamage is the damage a removal spell's first target takes, 0 for
// one that does not remove by damage.
func removalDamage(pu *protocol.PurposeView) int {
	if pu.Targets == nil || len(*pu.Targets) == 0 {
		return 0
	}
	return (*pu.Targets)[0].Damage
}

// castFromGraveyardValue is c cast as the ability resolves or this turn.
// A spell that targets only spells has nothing to aim at (the bot's own
// trigger is what lets it be cast), a wipe that costs the bot more than it
// takes is not cast, and a removal is worth the best opposing creature.
func (p *Policy) castFromGraveyardValue(st *state, c *protocol.CardView) float64 {
	if isCreature(c) || isPermanentSpell(c) {
		return p.returnedPermanentValue(st, c)
	}
	pu := c.Purpose
	if pu != nil && pu.TargetsSpell {
		return 0
	}
	ps := cardPurpose(c)
	if !p.purposePriced(ps) && pu != nil && pu.Answers != nil && slices.Contains(*pu.Answers, "remove") {
		return p.bestOpposingRemoval(st, removalDamage(pu))
	}
	return max(p.resolvedValueFor(st, c, 0, ps, false, false), 0)
}

// bestOpposingRemoval is the price of removing the opponents' best
// creature, 0 when they have none. A removal that deals damage (dmg > 0,
// Lightning Bolt) takes only a creature that much damage kills.
func (p *Policy) bestOpposingRemoval(st *state, dmg int) float64 {
	best := 0.0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me || !isCreature(c) || st.passesAway(c) || st.ownPasser(c) ||
			hasKeyword(c, "hexproof") || hasKeyword(c, "shroud") {
			continue
		}
		if dmg > 0 && (hasKeyword(c, "indestructible") || c.Toughness-c.DamageMarked > dmg) {
			continue
		}
		best = max(best, st.targetsValue(p.cfg, []targetRef{{Kind: "card", ID: c.InstanceID}}))
	}
	return best
}
