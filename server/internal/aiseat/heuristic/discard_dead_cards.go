package heuristic

import (
	"reflect"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_dead_cards.go is #7242's Config.DiscardSeesDeadCards: four more
// reasons a card in hand is the weakest one to keep, which the price by
// mana value did not see. Each came from a judged window.
//
//   - An opponent's Kaervek the Merciless deals each spell's mana value to
//     any target, so at 2 life casting Thought Vessel loses the game. A
//     spell like that keeps nothing (judged-da80e21d-2070-s3).
//   - A spell that only adds mana, for each of something nobody has, adds
//     none: Brightstone Ritual with no Goblin (judged-3f43e1c9-1821-s0).
//     It keeps nothing, unless the bot's own hand or commander would give
//     it something to count.
//   - A spell that only puts lands onto the battlefield is ramp the bot no
//     longer wants once it has RampWantCap sources and can cast all it
//     holds: Farseek at 11 lands (judged-d32a21ac-1795-s0). It goes before
//     a live spell but after a surplus land or rock: it finds the colour
//     the bot picks and takes a land out of the library
//     (discard-dead-91bac0ef-1300-s0).
//   - A land the bot can't play by the end of its next turn, behind better
//     lands in the same hand, is not the land drop DiscardLandFloor pays
//     for, once those better lands cast everything the bot holds
//     (judged-7833f2c6-658-s2: Swiftwater Cliffs behind a Mountain, with
//     the turn's land played). It keeps landWantedValue, under a two-mana
//     spell and over a one-mana one.

// spareRampShare is what spare ramp keeps per land it fetches, against a
// surplus land in hand: over the land, which a turn plays only one of, and
// under a one-mana spell.
const spareRampShare = 2.0

// deadInHand reports that casting nonland hand card c would lose the bot
// the game or do nothing at all.
func (st *state) deadInHand(cfg Config, c *protocol.CardView) bool {
	return cfg.DiscardSeesDeadCards && c != nil && !isLand(c) && (st.castPunishedToDeath(c) || st.addsNoMana(c))
}

// castPunishedToDeath reports that the damage opponents' permanents deal
// for a cast of c, its mana value for each trigger that declares
// damage_is_cast_mv, is at least the bot's life. The trigger's controller
// picks the target, and a lethal one is the pick to expect.
func (st *state) castPunishedToDeath(c *protocol.CardView) bool {
	if st.myEval == nil || st.myEval.CantLoseLife || st.myEval.NoDamage {
		return false
	}
	mv := manaValue(c.ManaCost, 0)
	if mv <= 0 {
		return false
	}
	dmg := 0
	for _, b := range st.bfCards() {
		if b.Controller == st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			r := &b.AbilityRows[i]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires == "you_cast" || r.Purpose.Targets == nil {
				continue
			}
			for _, t := range *r.Purpose.Targets {
				if t.DamageIsCastMV {
					dmg += mv
				}
			}
		}
	}
	return dmg > 0 && dmg >= st.myLife()
}

// addsNoMana reports that c only adds mana counted at resolution
// (mana_counted) and there is nothing to count, on the board or among the
// cards the bot could cast first.
func (st *state) addsNoMana(c *protocol.CardView) bool {
	if c.Purpose == nil || c.Purpose.ManaCounted == "" || st.seat == nil {
		return false
	}
	counts := isCreature
	board := st.view.Battlefield.Cards
	switch c.Purpose.ManaCounted {
	case "creatures":
		if st.controlledCreatures(false) > 0 {
			return false
		}
		board = nil
	case "creature_cards_in_your_graveyard":
		board = nil
		for _, g := range st.myGraveyardCards() {
			if isCreature(g) {
				return false
			}
		}
	case "creatures_of_subtype":
		sub := strings.ToLower(c.Purpose.ManaCountSubtype)
		if sub == "" {
			return false
		}
		counts = func(b *protocol.CardView) bool {
			return isCreature(b) && (hasSubtypeWord(b, sub) || hasKeyword(b, "changeling"))
		}
	default:
		return false
	}
	for _, cards := range [][]protocol.CardView{board, st.seat.Hand.Cards, st.seat.Command.Cards} {
		for i := range cards {
			if counts(&cards[i]) {
				return false
			}
		}
	}
	return true
}

// surplusRampKeep caps the keep value v of an instant or a sorcery that
// only puts lands onto the battlefield, once the bot wants no more mana.
// A landfall payoff on the bot's side is a reason to want the land.
func (st *state) surplusRampKeep(cfg Config, c *protocol.CardView, v float64) float64 {
	if !cfg.DiscardSeesDeadCards || c == nil || !(isType(c, "instant") || isType(c, "sorcery")) {
		return v
	}
	lands, ok := 0, onlyFetchesLands(c.Purpose)
	if ok {
		lands = c.Purpose.Lands
	} else if cfg.SpareRampSeesLandTutors {
		// #9965 (spare_land_tutor.go): Cultivate.
		lands, ok = landTutorRamp(c.Purpose)
	}
	if !ok {
		return v
	}
	sources := st.manaSources()
	if sources < cfg.RampWantCap || sources < st.dearestCast(c) || st.handShortOfMana(sources) || st.landfallPayoff(cfg) > 0 {
		return v
	}
	return min(v, st.landWantedValue(cfg, sources)*float64(lands)*spareRampShare)
}

// onlyFetchesLands reports that lands onto the battlefield are all that
// purpose ps declares.
func onlyFetchesLands(ps *protocol.PurposeView) bool {
	if ps == nil || ps.Lands <= 0 {
		return false
	}
	rest := *ps
	rest.Lands, rest.LandsUntapped, rest.Answers = 0, 0, nil
	return reflect.DeepEqual(rest, protocol.PurposeView{})
}

// spareLandDrop reports whether hand land c is behind as many better
// lands as the bot can play by the end of its next turn, when those
// lands bring its sources to LandsWanted and cast everything it holds. It
// refines LandFloorCountsHand, and says nothing with that off.
func (st *state) spareLandDrop(cfg Config, c *protocol.CardView, sources int) bool {
	if !cfg.DiscardSeesDeadCards || !cfg.LandFloorCountsHand || st.seat == nil {
		return false
	}
	drops := max(1, st.seat.LandDropsPerTurn)
	if st.myTurn && st.step != "end" && st.step != "cleanup" {
		drops += st.landDropsLeft()
	}
	hand := st.seatHand()
	better, seen := 0, false
	for i := range hand {
		h := &hand[i]
		if h.InstanceID == c.InstanceID {
			seen = true
			continue
		}
		if isLand(h) && st.landDropBefore(cfg, h, c, !seen) {
			better++
		}
	}
	if better < drops || sources+better < max(cfg.LandsWanted, st.dearestCast(nil)) {
		return false
	}
	for i := range hand {
		if h := &hand[i]; !isLand(h) && st.manaShort(cfg, h, sources, c.InstanceID) > 0 {
			return false
		}
	}
	return true
}

// landDropBefore reports whether the bot would rather play land a than
// land b: more mana, then untapped, then the colours the hand needs, then
// `first`, a's place in the hand.
func (st *state) landDropBefore(cfg Config, a, b *protocol.CardView, first bool) bool {
	if ma, mb := repeatableMana(a), repeatableMana(b); max(ma, 1) != max(mb, 1) {
		return ma > mb
	}
	if ta, tb := entersTappedLand(a), entersTappedLand(b); ta != tb {
		return tb
	}
	if fa, fb := st.landColorFit(cfg, a), st.landColorFit(cfg, b); fa != fb {
		return fa > fb
	}
	return first
}

// entersTappedLand reports that land c declares it always enters tapped.
func entersTappedLand(c *protocol.CardView) bool {
	return c.Purpose != nil && c.Purpose.LandEntry == "tapped"
}
