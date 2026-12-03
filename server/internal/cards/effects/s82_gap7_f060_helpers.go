package effects

// s82_gap7_f060_helpers.go — shared shapes for the S82 gap7 batch f060 (#6479).

// DrawThenTuckThis is "Draw a card, then put this artifact on top of its owner's
// library" (Sensei's Divining Top, and the third bullet of Jitte and Divining
// Top). The order is load-bearing: the draw comes off the library as the player
// left it, THEN the permanent is tucked, and the tuck waits for a prompt the draw
// asks (CR 608.2c, #4155). A permanent that left and came back is a new object and
// is not tucked (CR 400.7, #1432).
func DrawThenTuckThis() Effect {
	return Do(
		DrawCards{N: 1},
		Instruction(func(ctx *Context) error {
			if SourceIsNewObject(ctx.Game, ctx.Item) {
				return nil
			}
			return ctx.Game.TuckToLibraryForEffect(ctx.Source(), false)
		}),
	)
}
