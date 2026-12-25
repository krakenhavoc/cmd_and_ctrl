package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// class_level_casts.go — #7080, the third slice
// (Config.PriceClassLevelCasts): a Class level whose row fires on each
// spell its controller casts.
//
// Stormchaser's Talent 3 (an Otter for each instant or sorcery),
// Sorcerer Class 3 (each instant or sorcery deals each opponent at least
// 1), Leader's Talent 3 (a +1/+1 counter on each creature for each
// spell) and Bard Class 3 (two cards to play this turn for each
// legendary spell) declare Fires you_cast with the kind of spell
// (CastSpells), and the view stamps the row on the level-up
// (level_adds). firingRowYield knows no you_cast, so such a level kept
// the flat ActivateBase.
//
// The level is now worth what one firing does times the spells of that
// kind the bot expects to cast over engineTurns: the qualifying nonland
// cards in its hand, at most classCastsPerTurn a turn. One firing is
// firingValue (tokens, damage, life, draws) plus its tokens' declared
// bodies, its team counters (teamCountersFiring) and its impulse, each
// impulsed card at classImpulseShare of a card in hand: it is lost
// unless played the same turn, after the cast that fired it spent mana.

// classCastsPerTurn caps the spells counted for one of the bot's turns.
const classCastsPerTurn = 2

// classImpulseShare is the share of a card in hand one impulsed card of
// a you_cast firing is worth.
const classImpulseShare = 0.5

// classLevelCastsValue is what a you_cast level row adds over the
// window.
func (st *state) classLevelCastsValue(cfg Config, self *protocol.CardView, pp *protocol.PurposeView) float64 {
	n := st.expectedSpellCasts(self, pp.CastSpells)
	if n == 0 {
		return 0
	}
	return st.castFiring(cfg, pp) * float64(n)
}

// expectedSpellCasts is how many spells of kind the bot expects to cast
// over engineTurns: the nonland cards of that kind in its hand other
// than self, at most classCastsPerTurn a turn.
func (st *state) expectedSpellCasts(self *protocol.CardView, kind string) int {
	if st.seat == nil {
		return 0
	}
	n := 0
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if c.InstanceID == self.InstanceID || isLand(c) || !castKindMatches(c, kind) {
			continue
		}
		n++
	}
	return min(n, classCastsPerTurn*engineTurns)
}

// castKindMatches reports whether card c is a spell of a CastSpells
// kind.
func castKindMatches(c *protocol.CardView, kind string) bool {
	switch kind {
	case "":
		return true
	case "instant_or_sorcery":
		return isType(c, "instant") || isType(c, "sorcery")
	case "noncreature":
		return !isCreature(c)
	case "legendary":
		return isLegendaryLine(c.TypeLine)
	case "artifact", "creature", "enchantment":
		return isType(c, kind)
	case "colorless_creature": // #7331; the card as printed, not cast face down
		return isCreature(c) && len(c.Colors) == 0
	case "historic": // CR 700.6
		return isType(c, "artifact") || isLegendaryLine(c.TypeLine) || isType(c, "saga")
	}
	return false
}
