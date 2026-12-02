package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reversal of Fortune — Sorcery {4}{R}{R} (Fifth Dawn, #5604):
//
//	"Target opponent reveals their hand. You may copy an instant or sorcery
//	 card in it. If you do, you may cast the copy without paying its mana
//	 cost."
//
// The hand is revealed and its instant and sorcery cards offered, the pick
// optional and the card left in the hand (Word of Command's shape). The
// copy (CR 707.12) is made for you from the revealed card as last known and
// cast free during the resolution (CopyAndCast); the copy not cast ceases to
// exist, and the original never leaves their hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "938ba053-35f6-4424-a978-bf915709572c",
		Name:         "Reversal of Fortune",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ChooseFromRevealedHand{
				Player:   effects.TargetedPlayer(ctx),
				Filter:   effects.Or(effects.Instant(), effects.Sorcery()),
				Label:    "instant or sorcery card",
				Optional: true,
				Keep:     true,
				Then:     reversalOfFortuneCopy,
			}.Apply(ctx)
		},
	})
}

var reversalOfFortuneCopy = effects.RevealedPickThen("revealed-pick/reversal-of-fortune-copy-and-cast",
	func(ctx *effects.Context, pick game.RevealedPick) error {
		if len(pick.Chosen) == 0 {
			return nil
		}
		return effects.CopyAndCast{
			Cards:     []uuid.UUID{pick.Chosen[0].InstanceID},
			Player:    ctx.Controller(),
			Free:      true,
			LastKnown: true,
		}.Apply(ctx)
	})
