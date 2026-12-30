package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// spare_rock_dead_reanimation.go is the second half of #8225's
// Config.SpareRockWantsOnColor (spare_rock_on_color.go), from bot379:
// a card the rock's mana can't make castable is left out of the want, and
// a reanimation with nothing to return is such a card as surely as one
// short a colour.
//
// A mana rock given up to a cost is spare (spare_mana.go) when the bot's
// other sources still cover spareManaBar: with SpareRockHandNeed the two
// dearest cards in hand or the command zone together. A reanimation spell
// counted there at its mana value even when no graveyard held a creature
// card for it to return, so it can't be cast at all. On the wide table
// (golgari-reanimator, seed 37910302, round 5, seat 2) the bot held
// Zombify and Dread Return with every graveyard empty of creatures, the
// bar read 4 + 4 = 8 against its 6 other sources, Arcane Signet was a
// wanted rock (2.00 to sacrifice) and Deadly Dispute sacrificing it was
// priced −0.30. It passed 45 windows in a row, a whole round, with six
// mana open and the draw in hand.
//
// With SpareRockWantsOnColor on, a card in hand or the command zone whose every
// declared target is a graveyard card it reanimates is left out of that
// want while no graveyard holds a creature card. The test reads every
// graveyard, not only the caster's: a spell that may take an opponent's
// creature still counts while one is there. Every other reader of the
// hand's mana (ramp's deficit, the turn plan) is unchanged.

// reanimatesNothing reports that every target c declares is a
// reanimation and that no graveyard holds a creature card.
func (st *state) reanimatesNothing(c *protocol.CardView) bool {
	if c == nil || c.Purpose == nil || c.Purpose.Targets == nil || len(*c.Purpose.Targets) == 0 {
		return false
	}
	for _, t := range *c.Purpose.Targets {
		if !t.Reanimates {
			return false
		}
	}
	for _, g := range st.graveyard {
		if isCreature(g) {
			return false
		}
	}
	return true
}
