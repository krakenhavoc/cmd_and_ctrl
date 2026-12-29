package game

// temporary_keywords.go names the keywords a permanent has only until end
// of turn (#7243).
//
// Characteristic.Abilities is the layer pass's answer to "what keywords
// does it have", and says nothing about how long. A reader that prices a
// creature for what it will be next turn, the bot, needs to know that
// Localized Destruction's indestructible is gone at this turn's cleanup
// step (CR 514.2).

// TemporaryKeywordsForEffect lists the keywords in `c`'s effective
// abilities that a resolved effect gave it until the end of the CURRENT
// turn, in the order the effects were made. Left out: a keyword the
// permanent prints (or copied), one a longer-lasting resolved effect also
// gives it, and one it does not have any more.
//
// A keyword a static ability of another permanent gives as well (a lord)
// is not told apart: the layer pass keeps one token for both.
// Caller must hold g.mu.
//
// A view asking for every permanent builds one TurnEffects and asks it
// (turn_effects_view.go, #10072).
func (g *Game) TemporaryKeywordsForEffect(c *Card) []string {
	if g == nil || c == nil {
		return nil
	}
	return g.TurnEffectsLocked().TemporaryKeywords(c)
}
