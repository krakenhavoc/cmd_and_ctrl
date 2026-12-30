package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exposed_loyalty.go is Config.PriceExposedLoyalty (#7720): a minus
// loyalty ability is charged for the planeswalker it leaves within reach
// of an opposing attacker.
//
// costValue charges a minus ability its counters at one price each,
// however few are left. Grist, the Hunger Tide on 3 used its −2 on a small
// creature for a flat 1.34 sacrifice payoff, against 0.90 for the +1 that
// takes it to 4 (judged-4781eba2-1292-s1); Ugin, the Ineffable on 4 used
// its −3 on Erdwal Illuminator, a 1/3, and stayed at 1
// (judged-3c0bc43a-729-s1). On both boards no opposing creature had the
// power to take the walker down in one hit before the ability, and every
// opponent had one after it.
//
// The charge is what the planeswalker is still worth after the ability,
// the permanent the next swing takes (CR 306.8, 704.5i), times how much
// more likely the ability makes it that some opponent takes it: each
// opponent with an attacker of enough power is given exposedChance of
// sending it there and getting through, and the walker is lost if any one
// does. A creature the
// ability itself targets is left out of the reach, so a −3 that kills the
// one creature able to hit the walker is not charged. An opponent already
// able to finish the walker at its present loyalty adds nothing: the
// ability does not change that risk. Blockers are not counted; a flyer
// or a second attacker gets past one, and exposedChance stands for them.

// #8691 (Oathbreaker tables, lanes oath8 and bot352) adds three readings,
// each its own switch, all on in DefaultConfig and off in BaselineConfig
// (docs/bot-measurements/8691-a-minus-into-a-signature-bolt.md):
//
//   - ExposedLoyaltyBestLine: against a seat whose reach includes a
//     castable signature burn spell, "as it stands now" is the best loyalty
//     the walker could reach this turn instead: its loyalty now, or after
//     its best plus ability on offer. Garruk Wildspeaker on 3 beside a
//     castable Bolt (seed 85656, round 4) used his −1 for a Beast and
//     stayed on 2: on 3 he was "already in reach", so the −1 was charged
//     nothing, and the +1 to 4 got no credit for leaving the reach. It is
//     only that seat's: burn needs no attack and no unblocked creature, so
//     a plus out of its reach is a sure escape. Against combat reach alone
//     the escape is not sure, and lane oath8 measured the best line there
//     at 21 of 48 on the same deals (pairs 1 / 4 / 19), so a seat with no
//     signature burn is still read from the loyalty now.
//   - SignatureBurnReach: an opponent's damage signature spell that it may
//     cast now (no `cant_cast`) adds its damage to that seat's reach. At an
//     Oathbreaker table it sits face up in the command zone and comes back
//     after every cast (rule 906.12); Lightning Bolt from the command zone
//     killed more Oathbreakers than any other card in lane oath7's 48
//     games.
//   - GradedBurnReach: that damage is a second reach beside the seat's
//     biggest attacker, not one added to it (burnReachChance). Summed, a
//     walker that only the Bolt after a connected attack can finish read
//     as surely lost on its best line too, so the minus that leaves it to
//     either one alone was charged nothing: in bot352's re-decide of 36
//     table-B games the two switches above turned 4 Garruk +1s into the
//     −1, against 3 the other way. Summed, the pair measured 46.2% over
//     288 games (pairs 3 / 14); graded, 51.0% (pairs 6 / 3).

// exposedChance is the chance an opponent with an attacker able to finish
// the walker sends it and gets through.
const exposedChance = 0.5

// exposedLoyaltyCost is what m's minus loyalty cost adds for leaving its
// planeswalker within one attacker's reach.
func (p *Policy) exposedLoyaltyCost(st *state, m legal.Move) float64 {
	if !p.cfg.PriceExposedLoyalty || m.Kind != legal.KindActivate || m.Cost == nil || m.Cost.Loyalty >= 0 || len(st.opps) == 0 {
		return 0
	}
	src := st.bf[m.Source.String()]
	if src == nil || src.Controller != st.me || !loyaltyPermanent(src) {
		return 0
	}
	have := src.Counters["loyalty"]
	after := have + m.Cost.Loyalty
	best := have
	if p.cfg.ExposedLoyaltyBestLine {
		best = st.bestLoyaltyThisTurn(src.InstanceID, have)
	}
	if after <= 0 {
		// costValue already charges the whole permanent.
		return 0
	}
	skip := map[string]bool{}
	for _, t := range decode[activateParams](m.Params).Targets {
		skip[t.ID] = true
	}
	// The chance some opponent finishes the walker, after the ability
	// and on its best line (as it stands now with ExposedLoyaltyBestLine
	// off).
	safeAfter, safeNow := 1.0, 1.0
	for _, o := range st.opps {
		hit := st.biggestHit(o.ID, skip)
		base := have
		if p.cfg.SignatureBurnReach {
			if burn := st.signatureBurn(o.ID); burn > 0 {
				base = best
				if p.cfg.GradedBurnReach {
					safeAfter *= 1 - burnReachChance(hit, burn, after)
					safeNow *= 1 - burnReachChance(hit, burn, base)
					continue
				}
				hit += burn
			}
		}
		if hit >= after {
			safeAfter *= 1 - exposedChance
		}
		if hit >= base {
			safeNow *= 1 - exposedChance
		}
	}
	risk := safeNow - safeAfter
	if risk <= 0 {
		return 0
	}
	worth := st.permanentValue(src) + st.w.loyaltyChange(src, m.Cost.Loyalty)
	if worth <= 0 {
		return 0
	}
	return risk * worth
}

// burnReachChance is the chance a seat with an attacker of power hit and a
// signature spell dealing burn finishes a walker on loyalty
// (GradedBurnReach, #8691). Each reach that finishes it alone is taken
// with exposedChance, and the walker is lost if either is. A walker that
// needs both, the burn after an attack that connects, is lost only if
// both are: exposedChance squared. Summing the two read that walker as
// surely in reach, as if a Bolt and a Goblin Rabblemaster were one 5-power
// attacker.
func burnReachChance(hit, burn, loyalty int) float64 {
	alone := 0
	if hit >= loyalty {
		alone++
	}
	if burn >= loyalty {
		alone++
	}
	switch {
	case alone > 0:
		return 1 - math.Pow(1-exposedChance, float64(alone))
	case hit+burn >= loyalty:
		return exposedChance * exposedChance
	}
	return 0
}

// loyaltyPermanent reports whether c is a planeswalker, or a permanent
// with loyalty counters and a loyalty ability (#10150). Kaito, Bane of
// Nightmares "is a 3/4 Ninja creature" on its controller's turn, which
// replaces its card types (CR 205.1b), so it is no planeswalker in the
// window where its loyalty abilities are priced. On the opponents' turns
// it is one again, on the loyalty its −2 left, and the attackers the
// charge counts take it: three −2s from 4 in bot331's 32 games, each
// Kaito gone before its controller's next turn.
func loyaltyPermanent(c *protocol.CardView) bool {
	return isType(c, "planeswalker") || (c.Counters["loyalty"] > 0 && hasLoyaltyRow(c))
}

// biggestHit is the greatest power among seat's creatures that can attack,
// those in skip left out.
func (st *state) biggestHit(seat string, skip map[string]bool) int {
	best := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || !isCreature(c) || hasKeyword(c, "defender") || skip[c.InstanceID] {
			continue
		}
		best = max(best, combatPower(c))
	}
	return best
}

// bestLoyaltyThisTurn is the most loyalty the walker src could have after
// this decision's offer: have, or have plus its best plus ability among the
// moves on offer (#8691). A walker that has used its loyalty ability this
// turn is offered none, so it stays at have.
func (st *state) bestLoyaltyThisTurn(src string, have int) int {
	best := have
	for i := range st.landChoices {
		m := &st.landChoices[i]
		if m.Kind != legal.KindActivate || m.Cost == nil || m.Cost.Loyalty <= 0 || m.Source.String() != src {
			continue
		}
		best = max(best, have+m.Cost.Loyalty)
	}
	return best
}

// signatureBurn is the most damage seat's castable signature spells can
// deal a planeswalker (#8691): a card in its command zone marked as a
// signature spell, with no `cant_cast`, whose target entry deals fixed
// damage. The entry doesn't say what the target may be, so a creature-only
// burn spell counts too: the cautious side.
func (st *state) signatureBurn(seat string) int {
	sv := st.seatByID(seat)
	if sv == nil {
		return 0
	}
	best := 0
	for i := range sv.Command.Cards {
		c := &sv.Command.Cards[i]
		if !c.IsSignatureSpell || c.CantCast != "" || c.Purpose == nil || c.Purpose.Targets == nil {
			continue
		}
		for _, e := range *c.Purpose.Targets {
			if e.Damage > 0 {
				best = max(best, e.Damage)
			}
		}
	}
	return best
}
