package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_dig_reveal_9903.go — Floriferous Vinewall's look as a Do step
// that declares its footprint (#9903).

// LookAtTopMayRevealToHand is "look at the top N cards of your library. You
// may reveal a <Match> card from among them and put it into your hand. Put
// the rest on the bottom of your library in a random order" (Floriferous
// Vinewall). Key is the registered take; its definition reveals the card
// taken and puts the rest on the bottom in a random order
// (TakeRestOnBottomInRandomOrder), as DmuB04VinewallTake does. Its
// footprint is game.FootprintDigRevealToHand.
type LookAtTopMayRevealToHand struct {
	N     int
	Match CardPredicate
	Label string
	Key   TakeThen
}

func (s LookAtTopMayRevealToHand) Apply(ctx *Context) error {
	player := ctx.Controller()
	return TakeFromLibraryToHand{
		Player:   player,
		Cards:    ctx.Game.LookAtTopOfLibraryForEffect(player, s.N),
		Match:    s.Match,
		Max:      1,
		Optional: true,
		Label:    s.Label,
		Key:      s.Key,
	}.Apply(ctx)
}

func (s LookAtTopMayRevealToHand) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDigRevealToHand, N: s.N}, s.N > 0 && s.Key != (TakeThen{})
}
