package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f196_helpers.go — shapes the Unknown Event playtest planes of GAP7
// batch f196 (seam S7-02, #6479) share. Append-only.

// F196PigeonToken is New Coopenna's "1/1 white Pigeon creature token with
// flying". No such token card was printed; the template follows the card's
// text. It has no ability of its own, so it needs no catalog key.
func F196PigeonToken() game.Card {
	return game.Card{
		Name:      "Pigeon",
		TypeLine:  "Token Creature — Pigeon",
		Colors:    []string{"W"},
		Keywords:  []string{"flying"},
		Power:     1,
		Toughness: 1,
	}
}

// RevealUntilThenPutOntoBattlefieldFor is "<player> reveals cards from the top of
// their library until they reveal a <match> card. That player puts that card onto
// the battlefield, then puts the rest on the bottom of their library in a random
// order" (Jalira's Showroom): RevealUntilThenPutOntoBattlefield for a player
// other than the effect's controller. The card enters under that player's
// control. With no such card the whole run goes to the bottom.
func RevealUntilThenPutOntoBattlefieldFor(ctx *Context, player uuid.UUID, match CardPredicate, reason string) error {
	run, hit := RevealUntil(ctx, player, func(c game.Card) bool { return match(ctx.Game, player, c) }, reason)
	return PutFromLibraryOntoBattlefield{
		Player:   player,
		Cards:    run,
		Match:    func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return hit != uuid.Nil && c.InstanceID == hit },
		All:      true,
		ThenTail: PutRestOnBottomInRandomOrderTail,
	}.Apply(ctx)
}
