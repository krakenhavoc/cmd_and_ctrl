package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clash Me Outside — Plane — Clashablanca (Unknown Event playtest, GAP9
// seam S9-17, #6479):
//
//	"When you planeswalk here and at the beginning of your upkeep, clash
//	 with each opponent. The winner creates an Omenpath enchantment token
//	 with "Sacrifice this enchantment: Choose one - Planeswalk; or chaos
//	 ensues. Activate only as a sorcery." (Each clashing player reveals
//	 the top card of their library, then puts that card on their choice of
//	 the top or bottom. A player wins if their card had a greater mana
//	 value.)
//	 Whenever chaos ensues, clash with each opponent. The winner may cast
//	 the card they revealed without paying its mana cost."
//
// "Clash with each opponent" is one clash among the planar controller and
// every opponent (game.ClashWithEachOpponentForEffect): all reveal at
// once, each decides top or bottom in APNAP order, and the one whose card
// has a higher mana value than every other revealed card wins (CR
// 701.30d). A tie for the highest has no winner, and nothing happens.
//
// The winner's Omenpath is ClashMeOutsideOmenpathToken. The chaos winner
// may cast the card they revealed from wherever the clash left it in
// their library, top or bottom, during this resolution (CR 608.2g); a
// land is never cast. A card that is not cast stays where it is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f4867db9-53d1-4daf-af0a-f9d056069266",
		Name:         "Clash Me Outside",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Clash Me Outside — clash with each opponent; the winner creates an Omenpath",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.ClashWithEachOpponent{Then: ctx.ItemTail(clashMeOutsideOmenpath)}.Apply(ctx)
				}),
			effects.WheneverChaosEnsues("Clash Me Outside — clash with each opponent; the winner may cast the card they revealed",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.ClashWithEachOpponent{Then: ctx.ItemTail(clashMeOutsideCast)}.Apply(ctx)
				}),
		},
	})
}

var clashMeOutsideOmenpath = effects.CardTail("then/clash-me-outside-omenpath", func(ctx *effects.Context, o game.TailOutcome) error {
	winner, _, ok := effects.ClashWinner(o)
	if !ok {
		return nil
	}
	return (effects.CreateToken{Controller: winner, Template: effects.ClashMeOutsideOmenpathToken(), N: 1}).Apply(ctx.AsGroupMember())
})

var clashMeOutsideCast = effects.CardTail("then/clash-me-outside-cast", func(ctx *effects.Context, o game.TailOutcome) error {
	winner, card, ok := effects.ClashWinner(o)
	if !ok || card == uuid.Nil {
		return nil
	}
	g := ctx.Game
	const name = "Clash Me Outside"
	perm := game.CastPermission{
		Player:     winner,
		Zone:       game.ZoneLibrary,
		Duration:   g.UntilEndOfTurnDuration(),
		Cost:       "{0}",
		Timing:     game.TimingFlash,
		CastOnly:   true,
		Source:     ctx.Source(),
		SourceName: name,
		Label:      name + " — cast the card you revealed without paying its mana cost",
	}
	g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      winner,
		Source:       ctx.Source(),
		Reason:       name,
		Cards:        []uuid.UUID{card},
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Leave it in your library",
	})
	return nil
})
