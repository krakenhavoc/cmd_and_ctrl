package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// reanimate_engine.go — #7901: Whip of Erebos, a permanent whose
// activated row returns a creature card from its controller's graveyard.
//
// The heuristic priced Whip as a four-mana enchantment that does nothing
// (+1.70 on all 13 offers in bot66's games, never cast): its activated
// row declared no purpose, and a cast reads none of a permanent's
// activated rows for what it will do. The row now declares
// `reanimates_for_turn` (TargetPurpose.ReanimatesForTurn), so #7566's
// rowsReanimate counts a Whip on the battlefield as a way back for an
// Entomb or a self-mill. With Config.PriceReanimatingEngines:
//
//   - the activation's pick is the creature it is for one turn, as
//     unearth is priced (graveyard_return.go): the attack its haste makes
//     this turn, its enters effect and its enters removal, and with
//     ReturnsPayEnters the bot's own creature-enter payoffs. Not the
//     permanent it keeps, which reanimationValue would say;
//   - the cast of a permanent with a declared reanimating activated row
//     adds reanimateEngineShare of the best creature card in its
//     controller's graveyard (none when there is none): the return it
//     can make on a later turn;
//   - and the cast of a permanent whose static row gives other creatures
//     keywords (AbilityRow.GrantsKeywords, Whip's team lifelink) adds
//     each keyword's table value for each of the bot's creatures without
//     it, as keywordBonus prices a creature's own.

// reanimateEngineShare is how much of the best creature card in the
// graveyard a reanimating permanent's cast counts: the return is a turn
// or more away, costs mana each time, and an opponent may answer the
// permanent first.
const reanimateEngineShare = 0.5

// reanimateForTurnValue prices a declared one-turn reanimation's pick
// (TargetPurpose.ReanimatesForTurn) at the graveyard card id. ok is false
// when the switch, the entry or the card does not price it, which leaves
// reanimationValue's price.
func (p *Policy) reanimateForTurnValue(st *state, id string, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceReanimatingEngines || e == nil || !e.ReanimatesForTurn {
		return 0, false
	}
	c := st.graveyard[id]
	if c == nil || !isCreature(c) {
		return 0, false
	}
	hasty := withKeyword(c, "haste")
	v := p.hasteAttackValue(st, hasty) + p.entersValue(st, c, cardPurpose(c)) + p.enterRemovalValue(st, entersRemoves(c))
	if p.cfg.ReturnsPayEnters {
		v += st.creatureEnterPayoff(p.cfg)
	}
	return v, true
}

// withKeyword is a copy of c with keyword k among its abilities.
func withKeyword(c *protocol.CardView, k string) *protocol.CardView {
	if hasKeyword(c, k) {
		return c
	}
	out := *c
	out.Abilities = append(append([]string(nil), c.Abilities...), k)
	return &out
}

// reanimatingEngineValue is what the cast of permanent c adds for its
// declared reanimating activated rows and its static keyword grants (see
// the file comment). Zero with the switch off.
func (p *Policy) reanimatingEngineValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceReanimatingEngines || c == nil || c.Unimplemented || st.seat == nil {
		return 0
	}
	var v float64
	if activatedRowReanimates(c) {
		best := 0.0
		for i := range st.seat.Graveyard.Cards {
			g := &st.seat.Graveyard.Cards[i]
			if isCreature(g) && (g.Owner == "" || g.Owner == st.me) {
				best = max(best, st.w.CreatureValue(g))
			}
		}
		v += reanimateEngineShare * best
	}
	return v + p.teamKeywordGrantValue(st, c)
}

// activatedRowReanimates reports whether one of c's activated rows
// declares a reanimation of a card from a graveyard.
func activatedRowReanimates(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "activated" && purposeReanimates(r.Purpose) {
			return true
		}
	}
	return false
}

// teamKeywordGrantValue is what c's static keyword grants add to the
// bot's creatures on the battlefield: each keyword's table value, scaled
// by the Keyword weight, for each creature that does not have it yet.
func (p *Policy) teamKeywordGrantValue(st *state, c *protocol.CardView) float64 {
	var v float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "static" || r.GrantsKeywords == nil {
			continue
		}
		for _, k := range *r.GrantsKeywords {
			per := keywordTable[k]
			if per <= 0 {
				continue
			}
			for _, b := range st.bf {
				if b.Controller == st.me && isCreature(b) && b.InstanceID != c.InstanceID && !hasKeyword(b, k) {
					v += st.w.Keyword * per
				}
			}
		}
	}
	return v
}
