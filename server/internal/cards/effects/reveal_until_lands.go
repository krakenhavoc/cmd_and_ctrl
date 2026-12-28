package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// RevealUntilLandsIntoGraveyard is "[player] reveals cards from the top of
// their library until they reveal N land cards, then puts those cards into
// their graveyard" (Consuming Aberration, Balustrade Spy, Undercity Informer
// and Destroy the Evidence with 1, Mirko Vosk and Mind Funeral with 4, Mind
// Grind with X). The run is measured read-only and announced as one reveal, the
// Nth land included; a library with fewer lands is revealed whole.
//
// It isn't a mill: none of these cards has the word, so Bruvac the
// Grandiloquent doesn't double it and "whenever a player mills" doesn't see it
// (ADR 0013, amendment 2026-12-28). Exactly the revealed cards are put into the
// graveyard, as one move (game.PutCardsIntoGraveyardKeyedForEffect): a card
// that waits on a replacement's prompt holds the rest. `then`, a registered
// tail or zero, is told the cards that reached the graveyard.
func RevealUntilLandsIntoGraveyard(ctx *Context, player uuid.UUID, n int, then game.KeyedTail) error {
	var run []uuid.UUID
	if p := ctx.PlayerByID(player); p != nil && p.Library != nil && n > 0 {
		lands := 0
		for i := len(p.Library.Cards) - 1; i >= 0 && lands < n; i-- {
			run = append(run, p.Library.Cards[i].InstanceID)
			if p.Library.Cards[i].IsLand() {
				lands++
			}
		}
	}
	what := "a land card"
	if n > 1 {
		what = NumberWord(n) + " land cards"
	}
	if err := (RevealCards{Player: player, Cards: run, Reason: "reveal from the top until " + what}).Apply(ctx); err != nil {
		return err
	}
	return ctx.Game.PutCardsIntoGraveyardKeyedForEffect(run, then)
}

// TargetPlayerRevealsUntilLand is "target player reveals cards from the top of
// their library until they reveal a land card, then puts those cards into their
// graveyard" (Balustrade Spy, Undercity Informer).
func TargetPlayerRevealsUntilLand(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			return RevealUntilLandsIntoGraveyard(ctx, t.ID, 1, game.KeyedTail{})
		}
	}
	return nil
}
