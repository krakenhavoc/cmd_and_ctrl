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
	if !p.cfg.TutorPricesReanimation || st.seat == nil || !reanimates(c) || isLand(c) {
		return 0
	}
	life := st.seat.Life
	var worths []float64
	for i := range st.seat.Graveyard.Cards {
		g := &st.seat.Graveyard.Cards[i]
		if !isCreature(g) || p.cfg.GraveyardLeaversWorthless && g.LeavesGraveyard {
			continue
		}
		if c.Purpose.LosesLifeTargetManaValue && manaValue(g.ManaCost, 0) >= life {
			continue
		}
		worths = append(worths, st.keptPermanentValue(p.cfg, g))
	}
	held := 0
	for _, h := range st.seatHand() {
		if h.InstanceID != c.InstanceID && reanimates(&h) {
			held++
		}
	}
	if held >= len(worths) {
		return 0
	}
	slices.SortFunc(worths, func(a, b float64) int { return cmp.Compare(b, a) })
	v := worths[held]
	if short := st.manaShort(p.cfg, c, st.manaSources(), ""); short > 0 {
		v *= math.Pow(p.cfg.DistanceDiscount, float64(short))
	}
	return max(v, 0)
}
