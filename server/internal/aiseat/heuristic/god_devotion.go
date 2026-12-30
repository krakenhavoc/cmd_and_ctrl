package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// god_devotion.go is Config.PriceGodDevotion (#6659): a God whose
// "isn't a creature" devotion gate is not met is cast as the enchantment
// it will be, not as the creature its printed type line says.
//
// Heliod, Sun-Crowned is a 5/5 indestructible God for three mana, and
// the cast was priced as that body, 8.7 in judged-9cd574ee-398-s3, where
// Adeline on curve priced 6.0. With three white pips on the board Heliod
// enters as an enchantment with a lifegain trigger and a lifelink
// activation: no body. The view sends the gate on the card's purpose
// (creature_at_devotion), and the bot counts its devotion from the
// mana costs of its own permanents, the God's own included, as CR 700.5
// does once it is on the battlefield. Below the threshold the cast is
// priced as the card without the creature type, its power and its
// toughness; its rows and statics are priced as before.

// castAsGod is c as it would enter: c itself, or with the devotion gate
// unmet, a copy that is not a creature.
func (p *Policy) castAsGod(st *state, c *protocol.CardView) *protocol.CardView {
	if !p.cfg.PriceGodDevotion || c == nil || c.Purpose == nil || c.Purpose.CreatureAtDevotion == nil {
		return c
	}
	gate := c.Purpose.CreatureAtDevotion
	if gate.Threshold <= 0 || st.devotion(gate.Colors, c) >= gate.Threshold {
		return c
	}
	return notCreature(c)
}

// devotion is CR 700.5's devotion of the bot to the colour letters in
// colors (one symbol counts once whichever of them it is), over the mana
// costs of the permanents it controls and of extra, the card about to
// enter. A face-down permanent counts nothing (CR 708.2a).
func (st *state) devotion(colors string, extra *protocol.CardView) int {
	n := pipsOf(extra, colors)
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.FaceDown || (extra != nil && c.InstanceID == extra.InstanceID) {
			continue
		}
		n += pipsOf(c, colors)
	}
	return n
}

// pipsOf counts the mana symbols of c's mana cost that are any of the
// colour letters in colors: {W}, {W/U} and {W/P} are one each for "W".
func pipsOf(c *protocol.CardView, colors string) int {
	if c == nil {
		return 0
	}
	n := 0
	cost := c.ManaCost
	for {
		i := strings.IndexByte(cost, '{')
		if i < 0 {
			break
		}
		j := strings.IndexByte(cost[i:], '}')
		if j < 0 {
			break
		}
		if strings.ContainsAny(cost[i+1:i+j], colors) {
			n++
		}
		cost = cost[i+j+1:]
	}
	return n
}

// notCreature is c without the creature type, its creature subtypes,
// its power and its toughness: a God below its devotion (CR 205.1a).
func notCreature(c *protocol.CardView) *protocol.CardView {
	out := *c
	front, _, _ := strings.Cut(out.TypeLine, "—")
	words := strings.Fields(front)
	kept := words[:0:0]
	for _, w := range words {
		if !strings.EqualFold(w, "Creature") {
			kept = append(kept, w)
		}
	}
	out.TypeLine = strings.Join(kept, " ")
	out.Power, out.Toughness = 0, 0
	return &out
}
