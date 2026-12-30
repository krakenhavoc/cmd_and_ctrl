package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_once_each_turn.go — "<Then>. Do this only once each turn" as a
// Do step that declares its footprint (#9977, ADR 0018's hundred and
// thirty-eighth amendment).

// OnceEachTurn is "<Then>. Do this only once each turn" (CR 603.2h,
// Nykthos Paragon): Then runs only while the source's controller has not
// yet taken the action this turn, and taking it uses up the turn. The
// tally is the engine's per-object one, keyed on Done (a label of the
// card's own, distinct from its stack label) and read off the object the
// item came from (B28ItemDoneThisTurn), so a source that has left and
// come back is a new object with a tally of its own (CR 400.7).
//
// The step runs only once the item's "you may" has been answered yes (CR
// 603.5): a "no" never reaches it, so it takes no action and leaves the
// tally alone. The row's AppliesTo should also read the tally
// (B28DoneThisTurn), so no trigger is made once the turn's action is
// taken (CR 603.2h).
//
// Its footprint is a game.FootprintCondOnceEachTurn read, then every Then
// step's. Two items of the row from one object in one batch tie on the
// tally, so the check asks for that batch.
type OnceEachTurn struct {
	Done string
	Then []Applier
}

func (s OnceEachTurn) Apply(ctx *Context) error {
	if ctx.Item == nil || s.Done == "" || B28ItemDoneThisTurn(ctx.Game, ctx.Item, s.Done) {
		return nil
	}
	B28NoteDoneThisTurn(ctx.Game, ctx.Item, s.Done)
	for _, step := range s.Then {
		if err := step.Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s OnceEachTurn) footprints() ([]game.FootprintStep, bool) {
	if s.Done == "" || len(s.Then) == 0 {
		return nil, false
	}
	out := []game.FootprintStep{CondStep(game.FootprintCondOnceEachTurn, 0)}
	for _, step := range s.Then {
		more, ok := StepFootprints(step)
		if !ok {
			return nil, false
		}
		out = append(out, more...)
	}
	return out, true
}
