package heuristic

import (
	"cmp"
	"math"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// unused_rows.go is Config.PriceUnusedRows, the last rows of #6665 and
// #7041: cards whose activated row was priced at the flat ActivateBase,
// which the creature or the artifact it costs outweighs. In 846 windows
// Lobelia was never used.
//
//   - A free play from exile (Purpose.FreePlayExiled, Dauthi Voidwalker and
//     Lobelia's first mode) is the dearest card it reaches, and nothing
//     when it reaches none. It is kept for the bot's own main phase, when
//     a permanent or a land can be played.
//   - A creature from the hand or the top of the library
//     (PutsCreatureFromHandOrTop, Eladamri) is the creature when the bot
//     cannot pay for it, and its mana when it can.
//   - A mode that drains each opponent (LoseLifeEachOpponent on the mode:
//     Lobelia's second) is priced as the life it moves.
//   - A free cast off the top of the library (FreeCastTop, Perception
//     Bobblehead) is worth the chance of a hit in the cards it looks at, at
//     a discover's price (riders.go).
//   - So is a look at a fixed number of cards (FreeCastTopCount, #7941,
//     Aetherworks Marvel's six), with Config.PriceFreeCastTopCount. With
//     no mana-value cap a card is a hit at the library's nonland share
//     (uncappedSpellShare), and the hit is priced at uncappedFreeCastMana.
//     Marvel was offered 34 times in #3615 judged62's games and taken 0
//     times: its six energy (Weights.Energy) and its tap left it at −1.30
//     against the flat ActivateBase.

const (
	// cheapSpellShare is the share of a library that is a spell of mana
	// value 3 or less: 39% over the 24 precon decks of the arena's tables,
	// basics counted.
	cheapSpellShare = 0.4
	// freeCastBaseMana is the mana value cheapSpellShare was counted at.
	freeCastBaseMana = 3
	// uncappedSpellShare is the share of a library that is a spell at
	// all: the cap freeCastTopValue already puts on a share.
	uncappedSpellShare = 0.6
	// uncappedFreeCastMana is what an uncapped free cast's hit is priced
	// at: the dearest spell of several looked at, five mana.
	uncappedFreeCastMana = 5
)

// unusedRowsValue prices row when it, or a mode it is activated with,
// declares one of the shapes above. rest is the open mana left once row is
// paid.
func (p *Policy) unusedRowsValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, modes []int, rest int) (float64, string, bool) {
	if !p.cfg.PriceUnusedRows || row == nil {
		return 0, "", false
	}
	v, why, found := p.unusedRowValue(st, src, row.Purpose, false, rest)
	if row.Modes != nil {
		for _, m := range modes {
			if m >= 0 && m < len(row.Modes.Options) {
				if mv, mw, ok := p.unusedRowValue(st, src, row.Modes.Options[m].Purpose, true, rest); ok {
					v, why, found = v+mv, mw, true
				}
			}
		}
	}
	return v, why, found
}

// unusedRowValue prices what one declared purpose, a row's or that of the
// mode the bot chose, does.
func (p *Policy) unusedRowValue(st *state, src *protocol.CardView, d *protocol.PurposeView, mode bool, rest int) (float64, string, bool) {
	if d == nil {
		return 0, "", false
	}
	switch {
	case d.FreePlayExiled != "":
		return p.freePlayExiledValue(st, src, d.FreePlayExiled), "activate (a free play from exile)", true
	case d.PutsCreatureFromHandOrTop:
		return p.cheatedCreatureValue(st, rest), "activate (a creature onto the battlefield)", true
	case d.FreeCastTop != "":
		return p.freeCastTopValue(st, d.FreeCastTop, d.FreeCastMaxManaValue), "activate (a free cast off the library)", true
	case d.FreeCastTopCount > 0 && p.cfg.PriceFreeCastTopCount:
		return p.freeCastCountValue(st, d.FreeCastTopCount, d.FreeCastMaxManaValue), "activate (a free cast off the library)", true
	case mode && d.LoseLifeEachOpponent > 0:
		gifts := map[string]*giftAmounts{st.me: {lifeGain: d.LifeGain}}
		for i := range st.view.Seats {
			if s := &st.view.Seats[i]; s.ID != st.me && !s.Eliminated {
				gifts[s.ID] = &giftAmounts{lifeLoss: d.LoseLifeEachOpponent}
			}
		}
		return p.giftsValue(st, gifts, nil), "activate (drain each opponent)", true
	}
	return 0, "", false
}

// freeCardValue is a card played for nothing: the creature it is, or the
// mana value of any other card at a cast's price.
func (p *Policy) freeCardValue(st *state, c *protocol.CardView) float64 {
	if isCreature(c) {
		return max(st.w.Hand, st.w.CreatureValue(c))
	}
	return max(st.w.Hand, p.cfg.SpellPerMana*float64(manaValue(c.ManaCost, 0)))
}

func (p *Policy) freePlayExiledValue(st *state, src *protocol.CardView, which string) float64 {
	if !st.sorcerySpeed || src == nil {
		return 0
	}
	best := 0.0
	for i := range st.view.Exile.Cards {
		c := &st.view.Exile.Cards[i]
		if which == "source" {
			if c.ExiledWith != src.InstanceID {
				continue
			}
		} else if c.Owner == st.me || c.Counters[which] <= 0 {
			continue
		}
		if isLand(c) && (st.seat == nil || st.seat.LandDropsPerTurn <= st.seat.LandsPlayedThisTurn) {
			continue
		}
		best = max(best, p.freeCardValue(st, c))
	}
	return best
}

func (p *Policy) cheatedCreatureValue(st *state, rest int) float64 {
	best := 0.0
	take := func(c *protocol.CardView, fromHand bool) {
		if c.Name == "" || !isCreature(c) {
			return
		}
		v := p.cfg.DiscoverPerMana * float64(manaValue(c.ManaCost, 0))
		if !st.sorcerySpeed || manaValue(c.ManaCost, 0) > rest {
			v = st.w.CreatureValue(c)
			if fromHand {
				v -= st.w.Hand
			}
		}
		best = max(best, v)
	}
	hand := st.seatHand()
	for i := range hand {
		take(&hand[i], true)
	}
	// The library's cards on the wire are the ones the bot may see: the top
	// one, under Eladamri.
	if st.seat != nil && len(st.seat.Library.Cards) > 0 {
		take(&st.seat.Library.Cards[len(st.seat.Library.Cards)-1], false)
	}
	return best
}

// freeCastTopValue is a look at one card for each permanent of the subtype
// the bot controls, with one of them castable free at maxMana or less.
func (p *Policy) freeCastTopValue(st *state, subtype string, maxMana int) float64 {
	n := 0
	subtype = strings.ToLower(subtype)
	for _, c := range st.bfCards() {
		if c.Controller == st.me && hasSubtypeWord(c, subtype) {
			n++
		}
	}
	if st.seat != nil && st.seat.Library.Kind == "library" {
		n = min(n, st.seat.Library.Count)
	}
	share := st.spellShareOr(maxMana, min(cheapSpellShare*float64(maxMana)/freeCastBaseMana, 0.6))
	hit := 1 - math.Pow(1-share, float64(n))
	if st.ownLib != nil && st.ownLib.known != nil {
		hit = st.ownLib.nextHoldsSpell(n, maxMana)
	}
	return hit * (st.w.Hand + p.cfg.DiscoverPerMana*float64(maxMana))
}

// freeCastCountValue is a look at the top n cards with one of them
// castable free, at maxMana or less, or at any mana value when maxMana is
// 0 (#7941).
func (p *Policy) freeCastCountValue(st *state, n, maxMana int) float64 {
	if st.seat != nil && st.seat.Library.Kind == "library" {
		n = min(n, st.seat.Library.Count)
	}
	share, mana := st.spellShareOr(-1, uncappedSpellShare), uncappedFreeCastMana
	if maxMana > 0 {
		share = st.spellShareOr(maxMana, min(cheapSpellShare*float64(maxMana)/freeCastBaseMana, uncappedSpellShare))
		mana = maxMana
	}
	hit := 1 - math.Pow(1-share, float64(n))
	if st.ownLib != nil && st.ownLib.known != nil {
		hit = st.ownLib.nextHoldsSpell(n, cmp.Or(maxMana, -1))
	}
	return hit * (st.w.Hand + p.cfg.DiscoverPerMana*float64(mana))
}
