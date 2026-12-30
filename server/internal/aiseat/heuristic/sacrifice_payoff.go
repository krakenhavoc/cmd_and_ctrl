package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_payoff.go — #6984: an optional "you may sacrifice X. When you
// do, <payoff>" prompt, priced as the payoff less what X is worth.
//
// The prompt reaches the bot as an own_permanents pick of zero or one.
// Before this, only free counters (#6764) and a forced give-up (#2680)
// were priced there, so every answer to Ziatora's, Skyfisher Spider's,
// Chitterspitter's and Promise of Aclazotz's prompt scored 0 and the
// enumerator's first answer, "choose nothing", won: 0 of 92 such prompts
// were taken in #3615 round 13's 240 games.
//
// The trigger row now declares what the sacrifice buys
// (Purpose.SacrificePayoff), and with Config.PriceSacrificePayoffs each
// answer is the payoff, read for the permanent named, less its
// sacrifice cost (sacrificePayoffCost: a spare token costs the blocker it
// is, a card more than a token, a commander its tax, a death payoff pays
// back). "Choose nothing" stays at 0, so the bot sacrifices only when the
// payoff is worth more than what goes.

// sacrificePayoffRow is the SacrificePayoff the prompt's source declares
// on a triggered row, nil when it declares none or is gone.
func (st *state) sacrificePayoffRow(ch *protocol.PendingChoiceView) (*protocol.SacrificePayoffView, *protocol.CardView) {
	if ch == nil || ch.ChooseMin != 0 || ch.ChooseMax < 1 {
		return nil, nil
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return nil, nil
	}
	for _, r := range src.AbilityRows {
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.SacrificePayoff != nil {
			// #9900: a pick of more than one is a row that pays for
			// each (sacrifice_each_payoff.go).
			if ch.ChooseMax > 1 && !r.Purpose.SacrificePayoff.Each {
				return nil, nil
			}
			return r.Purpose.SacrificePayoff, src
		}
	}
	return nil, nil
}

// sacrificePayoffValue prices one answer to a declared sacrifice-payoff
// prompt: zero for "choose nothing", else the payoff for the permanent
// named less its sacrifice cost. ok is false for any other prompt.
func (p *Policy) sacrificePayoffValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceSacrificePayoffs {
		return 0, false
	}
	sp, src := st.sacrificePayoffRow(ch)
	if sp == nil {
		// #7081: an activated row's prompt (row_sacrifice_payoff.go).
		sp, src = p.activatedSacrificePayoff(st, ch)
	}
	if sp == nil {
		// #7771: a source gone before its ability resolved
		// (left_source_payoff.go).
		sp, src = p.leftSourcePayoff(st, ch)
	}
	if sp == nil {
		return 0, false
	}
	// #10253 (sacrifice_draws.go): an answer whose sacrifices draw the bot
	// past its library through its own Korvold loses the game.
	if len(named) > 0 && p.sacrificePromptDecks(st, named) {
		return suicideValue, true
	}
	if sp.Each {
		// #9900: any number, each paid for (sacrifice_each_payoff.go).
		if !p.cfg.PriceEachSacrificePayoff {
			return 0, true
		}
		return p.eachSacrificePayoff(st, sp, src, named), true
	}
	if len(named) != 1 {
		return 0, true
	}
	c := st.bf[named[0]]
	if c == nil || c.Controller != st.me {
		return 0, true
	}
	return p.sacrificePayoffGain(st, sp, src, c) - p.sacrificePayoffCost(st, c, named), true
}

// sacrificePayoffCost is what giving up c for a payoff costs: the
// sacrifice-outlet price (sacrificeCost: a spare token, a creature dying
// anyway, the bot's death payoffs), plus, for a card, what losing it for
// good adds to its board value (sacrificeLoss: the summoning sickness and
// tap that are this turn's only, the card, a commander's tax), plus the
// mana a mana engine's tap makes past the first (Config.PayoffManaEngines).
// A commander that just came down is not a 10-point fling.
func (p *Policy) sacrificePayoffCost(st *state, c *protocol.CardView, named []string) float64 {
	if v, ok := p.surplusLandSacrifice(st, c); ok {
		// #7258: and the colours it makes (land_give_up.go).
		return v + p.landGiveUpColors(st, c)
	}
	v := p.sacrificeCost(st, named) + p.landGiveUpColors(st, c)
	keep := 1.0
	if p.cfg.SacrificeDyingAnyway {
		keep -= p.dyingAnyway(st, c)
	}
	if p.exiledAnyway(st, c) {
		keep = 0
	}
	// #6724: the mana its tap makes past the first, which the board
	// value counts as one source (Config.PayoffManaEngines).
	if p.cfg.PayoffManaEngines {
		if n := repeatableMana(c); n > 1 {
			v += keep * st.w.ManaSource * float64(n-1)
		}
	}
	if c.IsToken {
		return v
	}
	cfg := p.cfg
	cfg.PriceSacrificeLoss = true
	// #8144: both sides by the share a self-returning permanent keeps.
	// #9468: and both with what it holds in exile (freed_exiles.go).
	if extra := st.sacrificeLoss(cfg, c) - p.sacrificedValue(st, c)*st.sacrificeReturnKeep(cfg, c) - st.freedExiles(cfg, c); extra > 0 {
		v += keep * extra
	}
	return v
}

// sacrificePayoffGain is what the payoff of sacrificing `gone` is worth.
func (p *Policy) sacrificePayoffGain(st *state, sp *protocol.SacrificePayoffView, src, gone *protocol.CardView) float64 {
	var v float64
	if sp.DamageAtPower && sp.DamageTo == "" && gone.Power > 0 {
		v += p.bestDamageAt(st, gone.Power, src)
	}
	if sp.DestroysNonland {
		v += p.bestDestroyNonland(st, src, gone)
	}
	if sp.DestroysCreatureOrPlaneswalker {
		v += p.bestDestroyCreatureOrPlaneswalker(st, src, gone)
	}
	v += p.namedPayoffGain(st, sp, src, gone) // #7668
	v += p.binnedCardValue(st, gone)          // #8698
	v += p.sacrificePayoffTokens(st, sp)      // #9900
	v += st.w.Hand * float64(sp.Draws)
	if sp.DrawsAtPower && p.cfg.SacrificePickReadsPayoff {
		// #7804: Altar of the Wretched (sacrifice_power_payoff.go).
		v += p.powerDrawsValue(st, gone, sp.MillsAtPower)
	}
	if sp.Populate > 0 {
		v += float64(sp.Populate) * p.bestPopulateCopy(st, gone)
	}
	if sp.SubtypeAnthemCounters > 0 && sp.AnthemSubtype != "" {
		// Each counter is +1/+1 to every creature of the subtype the bot
		// keeps, at least the one the source makes next.
		n := 0
		for _, c := range st.bfCards() {
			if c.Controller == st.me && c.InstanceID != gone.InstanceID && isCreature(c) && hasSubtypeWord(c, sp.AnthemSubtype) {
				n++
			}
		}
		v += float64(sp.SubtypeAnthemCounters*max(n, 1)) * (st.w.Power + st.w.Toughness)
	}
	if sp.ReturnsTarget && p.cfg.SacrificeReturnsTarget {
		// data50 (sacrifice_return.go): the target comes back.
		v += st.returnedTargetValue(src)
	}
	return v
}

// bestDamageAt is the best "any target" home for dmg damage from src: an
// opponent, or an opponent's creature or planeswalker it prices
// (damageCardValue). Never below zero: the target is chosen afterwards.
func (p *Policy) bestDamageAt(st *state, dmg int, src *protocol.CardView) float64 {
	best := 0.0
	for seat, e := range st.evals {
		if seat == st.me || e == nil || e.Eliminated || !st.isOpponent(seat) {
			continue
		}
		if v := p.giftsValue(st, map[string]*giftAmounts{seat: {damage: dmg}}, nil); v > best {
			best = v
		}
	}
	for _, c := range st.bfCards() {
		if c.Controller == st.me || p.payoffCantTarget(c, src) {
			continue
		}
		if v, ok := p.damageCardValue(st, c.InstanceID, dmg, src); ok && v > best {
			best = v
		}
	}
	return best
}

// bestDestroyNonland is the removal price of the best nonland permanent
// an opponent controls that "destroy" removes. `gone` is the permanent
// sacrificed for it, never the pick.
func (p *Policy) bestDestroyNonland(st *state, src, gone *protocol.CardView) float64 {
	best := 0.0
	for _, c := range st.bfCards() {
		if c.Controller == st.me || c.InstanceID == gone.InstanceID || isLand(c) || hasKeyword(c, "indestructible") || p.payoffCantTarget(c, src) {
			continue
		}
		if v := st.cardTargetValue(p.cfg, c.InstanceID); v > best {
			best = v
		}
	}
	return best
}

// surplusLandSacrifice is what a land given up for a payoff costs once
// the deck has the mana it wants (Config.SacrificeSurplusLands, #6984,
// Yuma, Proud Protector's draw): the keep value of a surplus land
// (landWantedValue past LandsWanted, #6816), when the bot's other mana
// sources and the lands in its hand still reach RampWantCap and nothing
// it holds needs more mana than it has. ok is false for anything else: a
// creature land, a land that makes more than one mana, one the deck
// still needs.
func (p *Policy) surplusLandSacrifice(st *state, c *protocol.CardView) (float64, bool) {
	if !p.cfg.SacrificeSurplusLands || !isLand(c) || isCreature(c) || repeatableMana(c) != 1 || len(c.AbilityRows) > 0 {
		return 0, false
	}
	rest := st.manaSources() - 1
	for _, h := range st.seatHand() {
		if isLand(&h) {
			rest++
		}
	}
	if rest < p.cfg.RampWantCap || st.handNeedsMana() {
		return 0, false
	}
	return st.landWantedValue(p.cfg, rest), true
}
