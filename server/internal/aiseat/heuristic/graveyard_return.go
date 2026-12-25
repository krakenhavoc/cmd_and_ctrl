package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_return.go — #7009: a graveyard row that puts its own card,
// or token copies of it, onto the battlefield.
//
// Encore, unearth and Skeleton Crew's "Return this card from your
// graveyard to the battlefield" declared no purpose, so each kept the
// flat ActivateBase (0.50) whatever the creature was: under
// InstantThreshold in every window but the bot's own main phase, where
// every cast outbid it. In 228 precon games none was used (0 of 84
// offers). The row now declares `returns_source`, and under
// Config.PriceGraveyardReturns it is priced by the creature it gets back:
//
//	battlefield  the card as a cast of it is priced (resolvedValueFor):
//	             its body, summoning-sick, and its enters effect
//	unearth      a body that leaves at the next end step, as dash and
//	             blitz are priced (temporary_body.go): its enters effect
//	             and the attack its haste makes this turn
//	encore       a hasty token copy per opponent, each sacrificed at the
//	             next end step: each copy's enters effect and its attack
//	             at the opponent it must attack
//
// With Config.ReturnsPayEnters (#7150) each creature that enters also pays
// the bot's own creature-enter payoffs (creatureEnterPayoff), as a token's
// does: Molten Gatekeeper's unearth, whose attack was worth nothing, is 3
// damage to each opponent with Purphoros and Impact Tremors out
// (judged-bc998c43-1873-s3).
//
// The card is in the graveyard, so no card leaves the hand. Its mana and
// energy are charged as every activation's are.

// graveyardReturnRow is the bot's own graveyard card the activation names
// and its row, when the row declares returns_source and the card is a
// creature.
func (st *state) graveyardReturnRow(cp activateParams) (*protocol.CardView, string, bool) {
	if st.bf[cp.SourceCardID] != nil {
		return nil, "", false
	}
	card := st.graveyard[cp.SourceCardID]
	if card == nil || !isCreature(card) || (card.Controller != "" && card.Controller != st.me) || (card.Owner != "" && card.Owner != st.me) {
		return nil, "", false
	}
	// A graveyard card's rows ride zone_abilities (ADR 0062 Decision 5).
	var row *protocol.ActivatedAbilityView
	for i := range card.ZoneAbilities {
		if card.ZoneAbilities[i].Index == cp.AbilityIndex {
			row = &card.ZoneAbilities[i]
			break
		}
	}
	if row == nil || row.Purpose == nil || row.Purpose.ReturnsSource == "" {
		return nil, "", false
	}
	return card, row.Purpose.ReturnsSource, true
}

// graveyardReturnValue prices one such activation (see the file comment).
// ok is false for any other activation, or with the switch off.
func (p *Policy) graveyardReturnValue(st *state, cp activateParams) (float64, string, bool) {
	if !p.cfg.PriceGraveyardReturns {
		return 0, "", false
	}
	card, kind, ok := st.graveyardReturnRow(cp)
	if !ok {
		return 0, "", false
	}
	ps := cardPurpose(card)
	enters := 0.0
	if p.cfg.ReturnsPayEnters {
		enters = st.creatureEnterPayoff(p.cfg)
	}
	// #8333 (life_share_loss.go): a share of each player's life, once for
	// each copy that enters.
	copies := 1
	if kind == "encore" {
		copies = len(st.opps)
	}
	share, _ := p.lifeShareLossValue(st, card, copies)
	switch kind {
	case "battlefield":
		v := enters + share + p.resolvedValueFor(st, card, 0, ps, false, false)
		if entersRemoves(card) == 0 {
			// #7040: the row declares what the card would.
			v += p.enterRemovalValue(st, st.graveyardRowRemoves(cp))
		}
		return v, "return it from the graveyard (its body)", true
	case "unearth":
		v := enters + share + p.hasteAttackValue(st, card) + p.entersValue(st, card, ps) + p.enterRemovalValue(st, st.graveyardRowRemoves(cp))
		return v, "unearth: its attack this turn and its enters effect", true
	case "encore":
		var v float64
		if st.myTurn && (st.step == "precombat_main" || st.step == "begin_combat") && !hasKeyword(card, "defender") {
			for _, o := range st.opps {
				declared, declaredPower := declaredAgainst(st, o.ID, p.cfg.FocusNeedsValue)
				if a, _ := p.attackValue(st, card, o, declared, declaredPower); a > 0 {
					v += a
				}
			}
		}
		v += float64(len(st.opps))*(enters+p.entersValue(st, card, ps)) + share
		// #7040: each copy's enters trigger removes its own creature.
		v += p.enterRemovalValue(st, len(st.opps)*st.graveyardRowRemoves(cp))
		return v, "encore: a hasty copy at each opponent this turn", true
	}
	return 0, "", false
}

// entersValue is the card's declared enters effect, as resolvedValueFor
// adds it to a cast.
func (p *Policy) entersValue(st *state, card *protocol.CardView, ps purposeSet) float64 {
	var v float64
	if p.purposePriced(ps) {
		v += p.purposeValue(st, ps, 0, card, false)
	}
	return v + p.unpricedRiderValue(st, ps, card)
}
