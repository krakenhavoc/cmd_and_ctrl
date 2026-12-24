package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// reveal_drain_top.go is Config.TopCardsFeedRevealDrain (#7953, #6764's
// judged-f3649a03-549-s1): what the bot leaves on top of its own library
// when a trigger of its own reveals the top card and drains each opponent
// by its mana value (Purpose.RevealsTopDrains: Yuriko, the Tiger's
// Shadow).
//
// Brainstorm at the bot's end step, Yuriko in play. It put back Swiftfoot
// Boots and Rapid Hybridization, the two cards it least wanted to hold.
// The next draw takes the first card back and Yuriko's first hit reveals
// the second, so both come back the turn after either way, and the only
// difference left is the drain: Boots second is 2 from each opponent,
// Orochi Soul-Reaver second is 6. #7691 priced put-back cards as redraws
// and lost 9-15 head to head; this prices only the drain.
//
// The drain is counted only where the trigger is likely to fire next
// turn: the bot controls a Ninja with power, and some live opponent has no
// creature that could block it (their creatures untap first, so a tapped
// one counts). The second card down is what the reveal takes: on a
// put-back of two or more cards from the hand, the most expensive named
// card, which the order prompt then puts second (revealDrainOrderValue).

// revealDrainPerPoint is what one point of mana value on the revealed card
// is worth: that much life from each live opponent, at the price of
// damage to an opponent, when such a trigger is likely to fire. Zero
// otherwise. Not discounted further: at half weight the 4 points Orochi
// adds over Boots at each of three opponents (1.8) lost to the 2.74 the
// hand prices Orochi over Boots at, though both are back in hand the
// next turn whichever is revealed.
func (p *Policy) revealDrainPerPoint(st *state) float64 {
	if !p.cfg.TopCardsFeedRevealDrain || st.view == nil {
		return 0
	}
	declared := false
	cards := st.view.Battlefield.Cards
	for i := range cards {
		c := &cards[i]
		if c.Controller != st.me {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.RevealsTopDrains {
				declared = true
			}
		}
	}
	if !declared {
		return 0
	}
	live := 0
	for _, o := range st.opps {
		if o != nil && !o.Eliminated {
			live++
		}
	}
	if live == 0 || !st.ninjaLikelyConnects() {
		return 0
	}
	return float64(live) * p.cfg.DamageToOpponent
}

// ninjaLikelyConnects reports whether a Ninja with power the bot controls
// has a live opponent with no creature that could block it.
func (st *state) ninjaLikelyConnects() bool {
	cards := st.view.Battlefield.Cards
	for i := range cards {
		n := &cards[i]
		if n.Controller != st.me || !isCreature(n) || combatPower(n) <= 0 || !strings.Contains(n.TypeLine, "Ninja") {
			continue
		}
		for _, o := range st.opps {
			if o == nil || o.Eliminated {
				continue
			}
			open := true
			for j := range cards {
				b := &cards[j]
				if b.Controller == o.ID && isCreature(b) && couldBlock(st, o.ID, n, b) {
					open = false
					break
				}
			}
			if open {
				return true
			}
		}
	}
	return false
}

// revealDrainPutBackValue is the drain a put-back from the bot's own hand
// onto its library feeds: the most expensive named card, revealed second.
// Zero for any other prompt, for fewer than two cards put back, or when no
// such trigger is likely.
func (p *Policy) revealDrainPutBackValue(st *state, ch *protocol.PendingChoiceView, named []string) float64 {
	if ch == nil || len(named) < 2 || ch.FromPlayer != st.me || !strings.Contains(ch.Reason, "on top of your library") {
		return 0
	}
	per := p.revealDrainPerPoint(st)
	if per == 0 {
		return 0
	}
	best := 0
	for _, id := range named {
		for i := range ch.Options {
			if c := &ch.Options[i]; c.InstanceID == id {
				best = max(best, manaValue(c.ManaCost, 0))
			}
		}
	}
	return per * float64(best)
}

// revealDrainOrderValue is the drain an order of the bot's own cards on
// top of its library feeds: the second card, which the reveal takes after
// the next draw.
func (p *Policy) revealDrainOrderValue(st *state, order []string, lookup func(string) *protocol.CardView) float64 {
	if len(order) < 2 {
		return 0
	}
	c := lookup(order[1])
	if c == nil || c.Owner != st.me {
		return 0
	}
	per := p.revealDrainPerPoint(st)
	if per == 0 {
		return 0
	}
	return per * float64(manaValue(c.ManaCost, 0))
}
