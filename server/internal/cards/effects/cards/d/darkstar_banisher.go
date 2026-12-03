package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Darkstar Banisher — Creature — Bat Cleric {1}{W}{B}, 2/2 (Alchemy:
// Bloomburrow, S82 GAP7 batch f105, #6479):
//
//	"Flying
//	 When this creature enters, exile target nonland permanent with mana
//	 value 4 or less an opponent controls.
//	 When this creature leaves the battlefield, the exiled card's owner
//	 seeks a card that shares a card type with the exiled card."
//
// The exile is permanent and linked to the Banisher as an object (CR 607.2a,
// Underworld Sentinel's door). The leaves trigger reads the card exiled with
// the Banisher as it last existed, and its owner seeks (seek.go, seam S7-03)
// one card of their own library that shares a card type with it, read on the
// exiled card as it is in exile. A Banisher that left before its enter
// ability resolved still exiles the card, which is linked to nothing: its
// leaves trigger has already resolved and seeks nothing. A token has ceased to exist in exile, so it links to
// nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7728e8b6-c226-49dd-b065-512d81e63a2b",
		Name:            "Darkstar Banisher",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Darkstar Banisher — exile target nonland permanent with mana value 4 or less an opponent controls",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						link, ok := ctx.SourceRef()
						if !ok || !effects.SourceIsStillThisPermanent(g, item) {
							return nil
						}
						id, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						return g.ExileLinkedKeyedForEffect(link, []uuid.UUID{id}, game.KeyedTail{})
					}),
				effects.TargetPermanent("target nonland permanent with mana value 4 or less an opponent controls",
					effects.Nonland(), effects.OpponentControls(), effects.ManaValueLE(4)),
			),
			effects.WhenThisLeaves("Darkstar Banisher — the exiled card's owner seeks a card that shares a card type with it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					link, ok := ctx.SourceRef()
					if !ok {
						return nil
					}
					for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(link)) {
						if c.IsToken() {
							continue
						}
						if err := (effects.Seek{Player: c.Owner, N: 1, Match: effects.SeekShareCardType(*c)}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
