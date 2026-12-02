package game

// ChooseModeAtRandomForEffect is "Choose one at random" over n bullets when
// the draw is made by a spell's cast-time value rather than by a ModeSpec
// (Jund 'Em Out, S82 #5465): the spell's bullets name cards, the choice is
// made as the spell is cast (CR 700.2a) with nothing for the caster to
// pick, and a copy of the spell keeps it (CR 700.2g, CastTimeValue). It is
// ChooseIndexAtRandomForEffect plus the EventModesChosenAtRandom
// announcement a ModeSpec.AtRandom draw makes (random_events.go), so a
// "whenever you choose one or more modes at random" trigger sees it. -1
// when n <= 0. Caller must hold g.mu (write).
func (g *Game) ChooseModeAtRandomForEffect(d RandomDraw, n int) int {
	i := g.ChooseIndexAtRandomForEffect(d, n)
	if i >= 0 {
		g.emitChoseAtRandomLocked(EventModesChosenAtRandom, d.Player, d.Source, 1)
	}
	return i
}
