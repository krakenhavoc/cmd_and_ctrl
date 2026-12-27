package heuristic

import (
	"cmp"
	"math"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_reanimation.go is Config.TutorPricesReanimation (#8528): a tutor
// to hand prices a reanimation spell by the creature it would return from
// the bot's own graveyard.
//
// tutorHandValue (#8068) prices a candidate as a card in hand, and an
// instant or a sorcery in hand is kept at DiscardSpellPerMana a mana. So
// Dread Return was 4.01 whatever the graveyard held. In bot194's Karador
// games (seed 19400000, turn 12) Razaketh, with Elesh Norn, Grand
// Cenobite, Sheoldred, Whispering One and four more creature cards in the
// bot's graveyard and nothing in hand to return them, took Grave Titan to
// hard-cast for six (14.49). Dread Return ranked sixth. The bot was on 3
// life the next turn and never cast Grave Titan.
//
// The spell is priced as the creature it would put onto the battlefield,
// held in hand at the spell's own cost: keptPermanentValue, the price a
// tutor puts on that creature card in hand, so the two compare on one
// scale. The reanimation spells already in hand take the best targets
// first, so a second spell is worth the next one down, and none when
// there is nothing left for it. Like any card in hand it is cut by
// DistanceDiscount for each mana the spell is short. Reanimate's life
// (LosesLifeTargetManaValue) rules out a target whose mana value is the
// bot's life or more. A card that leaves the graveyard on its own
// (Worldspine Wurm, #7763) is no target.
//
// Only a spell whose target is a creature card that reanimates
// (Reanimate, Dread Return, Animate Dead, Persist). Exhume returns a card
// for every player, and Living Death every creature card, so neither has
// one creature to price. A mass return is left as it was.
//
// Off (the baseline and `heuristic-without:TutorPricesReanimation`) the
// spell is its mana value, as before.

// tutorReanimationValue is what reanimation spell c, taken into the bot's
// hand by a tutor, is worth for the creature card it would return. Zero
// when c isn't a targeted reanimation, the switch is off, or the bot's
// graveyard has no target left for it.
func (p *Policy) tutorReanimationValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.TutorPricesReanimation || st.seat == nil || isLand(c) {
		return 0
	}
	// #8543 (conditional_returns.go): Victimize, by its two returns less its
	// sacrifice.
	terms := cardReturnTerms(c)
	if terms == nil && !reanimates(c) {
		return 0
	}
	life := st.seat.Life
	var worths []float64
	var yard []*protocol.CardView
	for i := range st.seat.Graveyard.Cards {
		g := &st.seat.Graveyard.Cards[i]
		if !isCreature(g) || p.cfg.GraveyardLeaversWorthless && g.LeavesGraveyard {
			continue
		}
		if c.Purpose.LosesLifeTargetManaValue && manaValue(g.ManaCost, 0) >= life {
			continue
		}
		worths = append(worths, st.keptPermanentValue(p.cfg, g))
		yard = append(yard, g)
	}
	held := 0
	for _, h := range st.seatHand() {
		if h.InstanceID == c.InstanceID {
			continue
		}
		if rt := cardReturnTerms(&h); rt != nil {
			held += returnCount(rt)
		} else if reanimates(&h) {
			held++
		}
	}
	short := func(v float64) float64 {
		if n := st.manaShort(p.cfg, c, st.manaSources(), ""); n > 0 {
			v *= math.Pow(p.cfg.DistanceDiscount, float64(n))
		}
		return max(v, 0)
	}
	if terms != nil {
		return short(p.returnTermsTotal(st, terms, yard, held, func(g *protocol.CardView) float64 { return st.keptPermanentValue(p.cfg, g) }))
	}
	if held >= len(worths) {
		return 0
	}
	slices.SortFunc(worths, func(a, b float64) int { return cmp.Compare(b, a) })
	return short(worths[held])
}
