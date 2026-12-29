package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// helpful_cast_pick.go is Config.HelpfulCastSparesOpponents (#7713,
// judged52).
//
// A spell whose statement declares only answers that help what it picks
// (a pump or a "survive" shield, with protect, prevent, combat grants or
// an animation beside it, and no "remove") was priced at its pick like
// removal: an opponent's creature at its full value, the bot's own at the
// flat OwnPermanentTarget. In judged52's 128 games Presumed Dead
// ("+2/+0, and when it dies return it") went at an opponent's creature in
// 24 of its 24 casts (seed 7840902, round 7: Radiant Essence at +5.87,
// the bot's own attacking Savanti at +0.40). A buff Aura declared
// Purpose.Aura "benefit" had the other half of the same mistake: its
// host was charged (aura_host.go), but the Aura's own card value was
// still credited, so with no creature of its own the bot cast Gigantiform
// on an opponent's Delighted Halfling at +1.11 over Mind Stone (seed
// 7841305, round 4), and Tezzeret's Touch went on an opponent's artifact
// in 4 of 6 casts.
//
// With the switch on, a helpful statement's pick of another player's
// creature is priced as a gift, the way beneficialPickValue prices a
// Beneficial trigger's: below nothing, its removal price taken back. And
// a cast whose every pick is another player's permanent, through such a
// statement or a buff Aura, keeps none of the card's own resolved value:
// what the spell does goes to that player.
//
// Config.CastReadsBeneficialClause (#9675) reads a clause the card declares
// Beneficial (game.TargetSpec.Beneficial) the same way, whatever else the
// spell does: Travel Preparations' "+1/+1 counter on each of up to two
// target creatures" declares no answer, and was priced as removing two
// opposing creatures (+46.56). A teammate's creature is worth what
// beneficialPickValue gives it, half the bot's own. A spell that also does
// something priced (Honor draws a card) keeps that.

// helpsItsPick reports whether statement purpose pv declares only answers
// that help what it picks, at least one of them a pump or a survive.
func helpsItsPick(pv *protocol.PurposeView) bool {
	if pv == nil || pv.Answers == nil || len(*pv.Answers) == 0 {
		return false
	}
	core := false
	for _, a := range *pv.Answers {
		switch a {
		case "pump", "survive":
			core = true
		case "protect", "prevent", "combat_grant", "animate":
		default:
			return false
		}
	}
	return core
}

// helpfulCastDelta is what the cast's helpful picks of another player's
// creatures are worth less what the ordinary target price gave them, for
// the caller to add to the targets' value. giftOnly reports that every
// pick is another player's permanent given the spell's help (a helpful
// statement's or a buff Aura's), so the caller credits the card nothing
// for what it does.
func (p *Policy) helpfulCastDelta(st *state, card *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) (delta float64, giftOnly bool) {
	if !p.cfg.HelpfulCastSparesOpponents || card == nil || len(targets) == 0 {
		return 0, false
	}
	buffAura := auraPurposeOf(card) == auraBenefit && p.cfg.PriceAuraPurpose && !p.isBestowCast(cp)
	giftOnly = true
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || c.Controller == st.me {
			giftOnly = false
			continue
		}
		if buffAura {
			// aura_host.go already charges the host.
			continue
		}
		if goadV, gift, ok := p.headsUpGoadAuraPick(st, card, c); ok {
			// judged143 (goad_aura_heads_up.go): heads-up its pump and goad
			// send the creature at the bot; it is no removal.
			gross, _ := p.pricedTargetsGross(st, []targetRef{t}, entryOf, card, card)
			if gift {
				tie := min(st.w.CreatureValue(c), 10) * p.cfg.OwnPermanentTarget / 20
				delta += -p.cfg.OwnPermanentTarget - tie - gross
			} else {
				delta += goadV - gross
				giftOnly = false
			}
			continue
		}
		if p.cfg.CastReadsBeneficialClause && castBeneficial(card, cp, t) && !p.isCounterBullet(card, cp, t, entryOf(t)) {
			gross, _ := p.pricedTargetsGross(st, []targetRef{t}, entryOf, card, card)
			delta += st.beneficialPickValue(p.cfg, []targetRef{t}, nil) - gross
			if st.helpsTheTeammate(t) || p.purposePriced(castPurpose(card, cp)) {
				giftOnly = false
			}
			continue
		}
		if !helpsItsPick(castStatementPurpose(card, cp, t)) || !isCreature(c) {
			giftOnly = false
			continue
		}
		gross, _ := p.pricedTargetsGross(st, []targetRef{t}, entryOf, card, card)
		tie := min(st.w.CreatureValue(c), 10) * p.cfg.OwnPermanentTarget / 20
		delta += -p.cfg.OwnPermanentTarget - tie - gross
	}
	return delta, giftOnly
}
