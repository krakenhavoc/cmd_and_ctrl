package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_each_player_goaded_bird_8680.go — Rendmaw, Creaking Nest's
// "each player creates a tapped 2/2 black Bird creature token with flying.
// The tokens are goaded for the rest of the game" as a Do step that
// declares a footprint (#8680).

// EachPlayerCreatesGoadedBird is Cmdr2S34EachPlayerCreatesGoadedBird as a
// Do step. Its footprint is the Bird's token step with TokenForEachPlayer:
// one tapped Bird entering under each player still in the game.
//
// The goad is a record on each new Bird (Card.Goads) and emits no event.
// Nothing but the Bird itself changes, and a Bird that didn't exist before
// the item resolved is no object another item in the batch could have
// read or written (CR 400.7), so its entry is the whole of what the batch
// can see: an item that reads the creatures on the battlefield already
// ties with that entry.
type EachPlayerCreatesGoadedBird struct{}

func (EachPlayerCreatesGoadedBird) Apply(ctx *Context) error {
	return Cmdr2S34EachPlayerCreatesGoadedBird(ctx)
}

func (EachPlayerCreatesGoadedBird) Footprint() (game.FootprintStep, bool) {
	tmpl := TokenCard("2/2 black Bird with flying")
	tmpl.Tapped = true
	step := game.FootprintTokenStep(game.FootprintCreateToken, 1, tmpl)
	step.TokenForEachPlayer = true
	return step, true
}
