package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Maelstrom — Plane — Alara (Planechase Anthology):
//
//	"When you planeswalk to The Maelstrom and at the beginning of your
//	 upkeep, you may reveal the top card of your library. If a permanent
//	 card is revealed this way, you may put it onto the battlefield. If you
//	 revealed a card but didn't put it onto the battlefield, put it on the
//	 bottom of your library.
//	 Whenever chaos ensues, return target permanent card from your
//	 graveyard to the battlefield."
//
// One triggered ability with two conditions. The reveal is the "you may"
// (asked first), the put is a second "you may" over the revealed card when
// it is a permanent card, and the bottom rider runs whether or not the put
// happened, for a card that is still on top of the library.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e28deac5-d3c4-48e9-974c-093e3122f317",
		Name:         "The Maelstrom",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("The Maelstrom — you may reveal the top card of your library",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "The Maelstrom — reveal the top card of your library?",
						Then:     theMaelstromReveal,
					}.Apply(effects.NewContext(g, item))
				}),
			effects.Targeting(effects.WheneverChaosEnsues("The Maelstrom — return target permanent card from your graveyard to the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.ReturnFromGraveyard{Target: t, Dest: game.ZoneBattlefield}.Apply(ctx)
				}),
				effects.TargetCardInGraveyard("target permanent card from your graveyard", effects.YouOwn(), effects.Permanent())),
		},
	})
}

// theMaelstromReveal is the "yes": reveal the top card, then offer to put it
// onto the battlefield when it is a permanent card. An on-disk key: never
// renamed, never reused.
var theMaelstromReveal = effects.MayYes("confirm/the-maelstrom-reveal", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	revealed := ctx.Game.RevealTopOfLibraryForEffect(r.Chooser, ctx.Source(), 1, "The Maelstrom — revealed from the top of the library")
	return effects.PutFromLibraryOntoBattlefield{
		Player:   r.Chooser,
		Cards:    revealed,
		Optional: true,
		Max:      1,
		ThenTail: effects.PutRestOnBottomInRandomOrderTail,
	}.Apply(ctx)
})
