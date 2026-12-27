package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_fit.go is #7331's Config.DrawFitsMana: what the bot's next draw is
// worth (drawValue, scry_value.go) reads the mana it has and the lands it
// holds. Every prompt that prices that draw shares it: a scry, a surveil,
// explore, and the card an order leaves on top of the bot's library.
//
// drawValue got three draws wrong, and a surveil "kept all on top" for
// each of them:
//
//   - A land. Any card in hand the bot could not cast made a land worth a
//     draw, however far off the card was, and lands already in hand did
//     not count toward LandsWanted. With seven sources and Ancient Stone
//     Idol ({10}) in hand a Swamp stayed over Pile On at 9 life
//     (judged-f26ce41e-1830-s2); with three lands in hand a fourth stayed
//     (judged-6bf484b6-633-s1).
//   - A card far out of reach kept 0.6 of its board price, so a 12/12 for
//     ten was the best draw there was on seven sources, and two lands
//     kept a five- and a six-drop on top (judged-bdb7bd48-426-s3).
//   - A mana rock kept its board price however much mana was out: Talisman
//     of Hierarchy on ten sources and an empty hand
//     (judged-79991f63-2604-s2).
//
// Now a land counts the lands in hand, and only a hand card within
// drawReach mana makes one wanted past LandsWanted. A card more than
// drawReach out of reach, and a plain rock the bot has no such use for,
// are worth what a late land is. A rock it does want is worth a little
// more than an unknown card (it tied with one before) and less than a
// wanted land, which is free to play.

// drawReach is how many mana past its sources and the lands in its hand
// the bot expects to find while a card still matters.
const drawReach = 2

// wantedRock is a wanted rock's worth as a draw, in ManaSource: between
// ScryKeep (1.0) and a wanted land's 1.5.
const wantedRock = 1.2

// drawFit is drawValue for the cards draw_fit.go prices. ok is false for
// any other card.
func (st *state) drawFit(cfg Config, c *protocol.CardView, sources int) (float64, bool) {
	late := st.w.ManaSource * 0.3
	wanted := st.landsWanted(cfg)
	if isLand(c) {
		if st.landsHeldBut(c)+sources < wanted || st.handWithinReach(sources) {
			return st.w.ManaSource * 1.5, true
		}
		return late, true
	}
	// A card that cycles is not stranded by its cost.
	if !cycles(c) && manaValue(castCost(c), 0)-sources-st.landsHeldBut(c) > drawReach {
		return late, true
	}
	if !isCreature(c) && isPermanentSpell(c) && repeatableMana(c) > 0 && len(c.AbilityRows) == 0 {
		if sources < wanted || st.handWithinReach(sources) {
			return max(st.w.ManaSource*wantedRock, st.cardValue(cfg, c)), true
		}
		return late, true
	}
	return 0, false
}

// handWithinReach reports whether the bot holds a nonland card it cannot
// cast yet but would with at most drawReach more mana. A {C} pip is left
// out (the zero Config), as in handShortOfMana.
func (st *state) handWithinReach(sources int) bool {
	hand := st.seatHand()
	for i := range hand {
		c := &hand[i]
		if isLand(c) {
			continue
		}
		if cost := castCost(c); cost != c.ManaCost {
			half := *c
			half.ManaCost = cost
			c = &half
		}
		if st.manaShort(Config{}, c, sources, "") > 0 && manaValue(c.ManaCost, 0)-sources-st.landsHeldBut(c) <= drawReach {
			return true
		}
	}
	return false
}

// castCost is the cheapest mana cost the bot could cast c for from its
// hand. A split card's ManaCost is both halves joined (CR 709.4b), so
// Connive // Concoct read as nine mana and a surveil on five lands binned
// it, though Connive costs four. An adventure or a prototype is a cheaper
// face in the same way, and a modal card with a land face costs nothing.
func castCost(c *protocol.CardView) string {
	switch c.Layout {
	case "split", "adventure", "prototype", "modal_dfc":
	default:
		return c.ManaCost
	}
	best := c.ManaCost
	for i := range c.Faces {
		f := &c.Faces[i]
		if f.ManaCost == "" {
			if c.Layout == "modal_dfc" && strings.Contains(f.TypeLine, "Land") {
				return ""
			}
			continue
		}
		if manaValue(f.ManaCost, 0) < manaValue(best, 0) {
			best = f.ManaCost
		}
	}
	return best
}

// cycles reports whether c has cycling or a typecycling (CR 702.29). A
// library card's view lists the keyword but not its zone_abilities.
func cycles(c *protocol.CardView) bool {
	for _, a := range c.Abilities {
		if strings.Contains(strings.ToLower(a), "cycling") {
			return true
		}
	}
	return false
}

// landsHeldBut counts the lands in the bot's hand, leaving out c.
func (st *state) landsHeldBut(c *protocol.CardView) int {
	n := 0
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) && hand[i].InstanceID != c.InstanceID {
			n++
		}
	}
	return n
}
