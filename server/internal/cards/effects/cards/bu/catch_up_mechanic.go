package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Catch-Up Mechanic — Creature — Human Artificer {4}{W}, 4/4 (Unknown Event,
// S82 gap7 f053, #6479):
//
//	"When this creature enters, choose one. If an opponent has at least 5
//	 more life than you, choose any number instead —
//	 • Put two +1/+1 counters on another target creature or Vehicle.
//	 • Return target artifact card from your graveyard to your hand.
//	 • Look at the top five cards of your library. Reveal an artifact card
//	   from among them and put it into your hand. Put the rest on the bottom
//	   of your library in a random order."
//
// Captain Kirk's trigger shape: the mode count is a hand-chosen condition read
// for the controller as the trigger is put on the stack (CR 603.3c), and the
// chosen modes resolve in printed order (CR 700.2d).
//
// No simplification.
func init() {
	catchUp := effects.WhenThisEnters("Catch-Up Mechanic — choose one (any number if an opponent has at least 5 more life than you)",
		func(*game.Game, *game.StackItem) error { return nil })
	catchUp.Modes = effects.ChooseOne(
		effects.ModeDoing("Put two +1/+1 counters on another target creature or Vehicle.",
			effects.Another(effects.TargetPermanent("another target creature or Vehicle", effects.Or(effects.Creature(), effects.HasSubtype("Vehicle")))),
			func(_ *game.StackItem, ctx *effects.Context, occ int) error {
				t, ok := effects.ModeTarget(ctx, occ)
				if !ok || !effects.OnBattlefield(ctx.Game, t.ID) {
					return nil
				}
				return effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 2}.Apply(ctx)
			}),
		effects.ModeDoing("Return target artifact card from your graveyard to your hand.",
			effects.TargetCardInGraveyard("target artifact card in your graveyard", effects.Artifact(), effects.YouOwn()),
			effects.ReturnTheModesGraveyardTargetToHand),
		effects.ModeDoing("Look at the top five cards of your library. Reveal an artifact card from among them and put it into your hand. Put the rest on the bottom of your library in a random order.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				player := ctx.Controller()
				return effects.TakeFromLibraryToHand{
					Player: player,
					Cards:  ctx.Game.LookAtTopOfLibraryForEffect(player, 5),
					Match:  effects.Artifact(),
					Max:    1,
					Key:    effects.TakeRevealRestBottomRandom,
				}.Apply(ctx)
			}),
	).AnyNumberIf(effects.AnOpponentHasAtLeastFiveMoreLife)
	effects.Register(effects.Spec{
		OracleID:     "2246853a-4626-4d2e-bb18-88277f8c9b69",
		Name:         "Catch-Up Mechanic",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{catchUp},
	})
}
