package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// symmetric_draw.go is Config.PriceSymmetricDraws (#6714): a draw each
// player gets is priced for every player it feeds.
//
// Folio of Fancies' "{X}{X}, {T}: Each player draws X cards" declared
// only `value`, so it took the flat activation price whatever its X and
// whoever drew. In #3615's round 9 the group-hug seat activated it in
// its own upkeep at 6 and 7 life, X=5 and X=8, with Supreme Verdict,
// Propaganda and Ghostly Prison in hand and a hand of 11 to 35 cards
// already: every opponent drew as many cards as it did, and the mana the
// main phase needed was gone (five windows, judged wrong blind).
//
// The row now declares EachPlayerDrawsX. The bot's own X is priced as
// draw_value.go prices a draw, by the room its hand has; with no maximum
// hand size (Folio's own static) the room is what a hand of the default
// size can use, since a 20-card hand casts no more than a full one. Each
// live opponent's X is a gift, priced by giftsValue at the opposition
// weights, as a draw given to a targeted opponent is.
//
// #7764 (Config.PriceFixedSymmetricDraws): a printed number declared as
// EachPlayerDraws is priced the same way. Temple Bell's "{T}: Each player
// draws a card" declared only `value` and took the flat activation price:
// in data62's seed 7930800 the bot tapped it three times at 7 and 3 life
// with three opponents at the table, a card for each of them for its own
// one, and in a duel (seed 7930705) on five turns running at +0.50 each.

// defaultMaxHandSize is the hand-size cap of CR 402.2.
const defaultMaxHandSize = 7

// symmetricDrawValue is what a declared each-player draw of `x` is worth
// to the bot: its own cards less what the opponents' cards are worth to
// them. Zero for a purpose that declares none, or under the switch off.
func (p *Policy) symmetricDrawValue(st *state, ps purposeSet, x int, self *protocol.CardView) float64 {
	if !ps.eachDrawsX && ps.eachDraws > 0 && p.cfg.PriceFixedSymmetricDraws {
		// #7764: a printed number (Temple Bell's 1) is priced as an X.
		x = ps.eachDraws
	} else if !ps.eachDrawsX {
		return 0
	}
	if !p.cfg.PriceSymmetricDraws || x <= 0 {
		return 0
	}
	n := float64(x)
	kept := min(max(st.usableDrawRoom(self), 0), n)
	own := st.w.Hand * (kept + drawOverflowShare*(n-kept))
	gifts := map[string]*giftAmounts{}
	for id, e := range st.evals {
		if id == st.me || e == nil || e.Eliminated {
			continue
		}
		gifts[id] = &giftAmounts{draws: x}
	}
	st.moveDraws = x
	given := p.giftsValue(st, gifts, self)
	st.moveDraws = 0
	return own + given + p.ownPunisherDrain(st, x)
}

// ownPunisherDrain is Config.PriceOwnDrawPunishers (#6724): what an
// each-player draw of x takes from the opponents through the bot's own
// per-draw punishers, each opponent's lost life at DamageToOpponent and
// LethalBonus for each seat it kills, as xDrainCastValue prices
// Exsanguinate. A punisher is a row of the bot's that declares Fires
// "opponent_draw" with DrawerLosesLife (Scrawling Crawler's 1, Nekusar's
// 1, Sheoldred's 2), draw_punisher.go's declaration read from the other
// side. Folio of Fancies for X=1 with Scrawling Crawler out makes the seat
// on 1 draw and lose its last life; priced as a gift of a card to each
// opponent, it was −0.60 and the bot passed (judged-ca6e3e44-1248-s0).
func (p *Policy) ownPunisherDrain(st *state, x int) float64 {
	if !p.cfg.PriceOwnDrawPunishers || x <= 0 || st.view == nil {
		return 0
	}
	per := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "opponent_draw" && r.Purpose.DrawerLosesLife > 0 {
				per += r.Purpose.DrawerLosesLife
			}
		}
	}
	if per <= 0 {
		return 0
	}
	loss := per * x
	v := 0.0
	for id, e := range st.evals {
		if id == st.me || e == nil || e.Eliminated || e.CantLoseLife || e.Life <= 0 {
			continue
		}
		v += p.cfg.DamageToOpponent * float64(min(loss, e.Life))
		if loss >= e.Life {
			v += p.cfg.LethalBonus
		}
	}
	return v
}

// usableDrawRoom is drawRoom, with a hand of no maximum size capped at
// the default: the cards past it are cards the bot cannot cast before
// it draws again.
func (st *state) usableDrawRoom(self *protocol.CardView) float64 {
	if st.seat == nil || st.seat.MaxHandSize >= 0 {
		return st.drawRoom(self)
	}
	held := st.seat.Hand.Count
	if self != nil && st.mine[self.InstanceID] != nil && held > 0 {
		held--
	}
	plays := 2
	if st.myTurn {
		plays = 1
	}
	return float64(defaultMaxHandSize - held + plays)
}
