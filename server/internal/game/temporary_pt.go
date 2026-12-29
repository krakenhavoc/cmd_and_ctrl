package game

// temporary_pt.go says how much of a permanent's power and toughness is an
// "until end of turn" change (#9463).
//
// CurrentPower and CurrentToughness are what the creature is now, and say
// nothing about how long. A reader that prices a creature for what it will
// be next turn, the bot, needs to know that Finality's -4/-4 is gone at
// this turn's cleanup step (CR 514.2), as TemporaryKeywordsForEffect tells
// it for keywords.

// TemporaryPTForEffect is what the resolved "gets +P/+T until end of turn"
// effects that end with the CURRENT turn add to c's power and toughness,
// negative for a shrink. Zero for a permanent none affects, and for one
// whose power and toughness are switched or fixed by an effect, where the
// amounts do not say what it will be. A temporary change of BASE power and
// toughness ("becomes 0/1 until end of turn") is not read.
// Caller must hold g.mu.
// A view asking for every permanent builds one TurnEffects and asks it
// (turn_effects_view.go, #10072).
func (g *Game) TemporaryPTForEffect(c *Card) (power, toughness int) {
	if g == nil || c == nil {
		return 0, 0
	}
	return g.TurnEffectsLocked().TemporaryPT(c)
}
