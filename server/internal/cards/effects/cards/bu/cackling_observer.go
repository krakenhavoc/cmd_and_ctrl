package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cackling Observer — Creature — Imp {1}{B}{B}, 3/1 (Alchemy: Murders at
// Karlov Manor, S82 GAP8 g059, seam S8-33, #6479):
//
//	"Flying
//	 When Cackling Observer enters, target opponent reveals each nonland card
//	 in their hand. You choose one of those cards and exile it.
//	 When Cackling Observer leaves the battlefield, the exiled card's owner
//	 seeks a nonland card with lesser mana value than the exiled card."
//
// The reveal shows only the hand's nonland cards (RevealOnlyMatching, the
// S8-33 piece); the lands stay hidden. The chosen card is exiled linked to
// the Observer as the object it is (CR 607.2a), and the leaves trigger reads
// the card still exiled with that object: its owner seeks a nonland card whose
// mana value is less than the exiled card's. An Observer that left before its
// enters trigger resolved has no exiled card when it leaves, and nothing is
// sought; a card moved out of exile since is no longer "the exiled card".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1532315b-dc7d-4fc5-ae86-e96ff6a02d5f",
		Name:            "Cackling Observer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Cackling Observer — target opponent reveals each nonland card in their hand; you choose one and exile it",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						return effects.ChooseFromRevealedHand{
							Player:             effects.TargetedPlayer(ctx),
							Filter:             effects.Nonland(),
							Label:              "nonland card",
							Exile:              true,
							Linked:             true,
							RevealOnlyMatching: true,
						}.Apply(ctx)
					}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
			effects.WhenThisLeaves("Cackling Observer — the exiled card's owner seeks a nonland card with lesser mana value",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ref, ok := ctx.SourceRef()
					if !ok {
						return nil
					}
					type exiled struct {
						owner uuid.UUID
						mv    int
					}
					var cards []exiled
					for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
						if c.IsToken() {
							continue
						}
						cards = append(cards, exiled{owner: c.Owner, mv: c.ManaValue()})
					}
					nonland := effects.Nonland()
					for _, c := range cards {
						if err := (effects.Seek{Player: c.owner, N: 1, Match: func(x game.Card) bool {
							return nonland(g, c.owner, x) && x.ManaValue() < c.mv
						}}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
