package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// player_harm_cast.go is Config.PlayerHarmKeepsProxy (#8571): a cast that
// declares only harm to the opponent it names (cards discarded, life lost)
// keeps the price of a spell aimed at a player.
//
// A priced entry replaces that price and the mana-value proxy with the
// change in the seat's strength (giftsValue). For a removal that is the
// better number. For one opponent's card or three life it is less than the
// card the bot spends, at two seats and at four, so a bot that knew what
// Stupor did hardly ever cast it, while an undeclared Mind Rot was cast. Declaring
// Thoughtseize, Mind Rot and Bump in the Night would have benched them.
//
// With the switch on, such a cast is priced as an undeclared one is, and the
// declaration sharpens it:
//
//   - discards count only as far as the player has cards: nothing, proxy
//     included, at an empty hand, half for two discards at one card;
//   - LethalBonus is paid only when the declared loss is a kill
//     (CR 704.5a), where an undeclared pick bets on it at FinishLife.
//
// A pick that also gives the player something, a pick of the bot or a
// teammate, and a cast with any other priced pick keep the declared price.

// harmsPlayerOnly reports whether e takes cards or life from its player and
// gives them nothing.
func harmsPlayerOnly(e *protocol.TargetPurposeView) bool {
	return e != nil && (e.Discards > 0 || e.LifeLoss > 0) && !e.DamageIsX &&
		e.Draws == 0 && !e.DrawsIsX && e.Tokens == 0 && e.LifeGain == 0 && e.ExtraTurns == 0
}

// playerHarmCast is the target price of a cast whose priced picks are all
// such harm, and the share of the proxy it keeps. ok is false for every
// other cast.
func (p *Policy) playerHarmCast(st *state, card *protocol.CardView, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) (value, proxy float64, ok bool) {
	if !p.cfg.PlayerHarmKeepsProxy || !p.cfg.PriceTargetPurposes || card == nil || isPermanentSpell(card) {
		return 0, 0, false
	}
	var rest []targetRef
	harmed := 0
	for _, t := range targets {
		e := entryOf(t)
		if t.Kind != "player" || !harmsPlayerOnly(e) {
			rest = append(rest, t)
			continue
		}
		seat := st.evals[t.ID]
		if seat == nil || seat.Eliminated || st.ally(t.ID) {
			return 0, 0, false
		}
		harmed++
		v, share := p.playerHarmValue(st, seat, t.ID, e)
		value += v
		proxy += share
	}
	if harmed == 0 {
		return 0, 0, false
	}
	if len(rest) > 0 {
		v, priced := p.pricedTargetsValue(st, rest, entryOf, card, card)
		if priced {
			return 0, 0, false
		}
		value += v
		proxy = float64(harmed) // the rest of the spell is the proxy's too
	}
	return value, proxy / float64(harmed), true
}

// playerHarmValue prices one such pick, and says how much of the harm the
// player can suffer.
func (p *Policy) playerHarmValue(st *state, seat *SeatEval, id string, e *protocol.TargetPurposeView) (value, share float64) {
	share = 1
	if e.LifeLoss == 0 && e.Damage == 0 && e.Sacrifices == "" {
		share = min(1, float64(st.handCount(id))/float64(e.Discards))
	}
	value = share*p.cfg.DamageToPlayer*st.leaderBoost(p.cfg, id) + st.playerPickRank(p.cfg, id)
	// #9869 (star_ally_face.go): no finishing premium at a Star ally of
	// convenience.
	if loss := e.LifeLoss + e.Damage; loss > 0 && !seat.CantLoseLife && !st.starSparesFace(p.cfg, id) {
		switch {
		case loss >= seat.Life:
			value += p.cfg.LethalBonus
		case seat.Life <= st.w.DangerLife:
			value += p.cfg.DamageToPlayer * 3
		}
	}
	return value, share
}

// handCount is the number of cards in seat `id`'s hand.
func (st *state) handCount(id string) int {
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == id {
			return s.Hand.Count
		}
	}
	return 0
}
