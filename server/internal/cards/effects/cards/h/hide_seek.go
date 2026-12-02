package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hide // Seek — Split Instant {R}{W} // {W}{B} (Dissension, S82 OLD gap d071,
// #5598), the two halves registered as ADR 0034 faces (Trial // Error's shape):
//
//	Hide: "Put target artifact or enchantment on the bottom of its owner's
//	       library."
//	Seek: "Search target opponent's library for a card and exile it. You gain
//	       life equal to its mana value. Then that player shuffles."
//
// Hide tucks to the bottom through the ordinary library route. Seek is Bitter
// Ordeal's search of another player's library (the caster picks, the card is
// exiled, the library shuffles), and the life gain is the keyed tail that reads
// the exiled card's mana value. The life is gained even if the library had no
// card to find only when a card was exiled: nothing found, nothing gained.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "60e59923-ecd9-457e-b772-693138e05ab2",
		Name:         "Hide",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetPermanent("target artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return ctx.Game.TuckToLibraryForEffect(id, true)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "60e59923-ecd9-457e-b772-693138e05ab2#1",
		Name:         "Seek",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			victim := effects.TargetedPlayer(ctx)
			if victim == uuid.Nil {
				return nil
			}
			return effects.SearchLibrary{
				Player:       ctx.Controller(),
				LibraryOwner: victim,
				Dest:         game.ZoneExile,
				Limit:        1,
				Shuffle:      true,
				Reason:       "Seek — search target opponent's library for a card and exile it",
				ThenTail:     ctx.ItemTail(seekGainLife),
			}.Apply(ctx)
		},
	})
}

var seekGainLife = effects.CardTail("then/s82-old-d071-seek-gain-life", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(o.IDs[0])
	if !ok || c.ManaValue() <= 0 {
		return nil
	}
	return effects.GainLife{Player: ctx.Controller(), Amount: c.ManaValue()}.Apply(ctx)
})
