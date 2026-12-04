package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Power Without Equal — Scheme (Duskmourn Commander, GAP7 batch f216, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, draw three cards. You have no
//	 maximum hand size until your next turn. If you control six or more
//	 lands, you may cast up to three spells from your hand without paying
//	 their mana costs."
//
// Three instructions in printed order. "Until your next turn" is Live Long
// and Prosper's granted no-maximum entry. The casts are made during the
// resolution (CR 608.2g) through I Am Duskmourn's free hand-cast offer,
// asked up to three times, one spell each; declining one ends the run.
//
// No simplification.
func init() {
	const name = "Power Without Equal"
	// The continuations are registered here, not at package level: each
	// runs the offer that names them (an initialization cycle as a var).
	for k, key := range []string{"choose-cards/power-without-equal-second", "choose-cards/power-without-equal-third"} {
		powerWithoutEqualNext = append(powerWithoutEqualNext, effects.AskedPick(key, func(ctx *effects.Context, r game.CardsChosen) error {
			if len(r.Picked) == 0 {
				return nil
			}
			powerWithoutEqualOffer(ctx.Game, r.Chooser, r.Source, k+1)
			return nil
		}))
	}
	effects.Register(effects.Spec{
		OracleID:     "f6af8de1-4f92-4d18-a95a-c160d91830bb",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 3},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — draw three cards; no maximum hand size until your next turn; with six or more lands, cast up to three spells from your hand free",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					you := item.Controller
					if err := (effects.DrawCards{N: 3}).Apply(ctx); err != nil {
						return err
					}
					if err := g.GrantHandSizeForEffect(you, game.HandSizeNoMaximum, 0,
						name+" — no maximum hand size", item.SourceCardID,
						effects.DurationUntilYourNextTurn(ctx, you)); err != nil {
						return err
					}
					if effects.B02CountLandsControlledBy(g, you) < 6 {
						return nil
					}
					powerWithoutEqualOffer(g, you, item.SourceCardID, 0)
					return nil
				}),
		},
	})
}

// powerWithoutEqualOffer offers the k-th (0-based) free cast from hand.
func powerWithoutEqualOffer(g *game.Game, you, source uuid.UUID, k int) {
	perm := effects.AnySpell.On(g.FreeCastFromHandPermission(you, source, "Power Without Equal"))
	candidates := effects.FreeCastCandidates(g, &perm, effects.AllHandCardIDs(g, you))
	if len(candidates) == 0 {
		return
	}
	var then game.ChooseCardsThen
	if k < len(powerWithoutEqualNext) {
		then = powerWithoutEqualNext[k]
	}
	g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      you,
		Source:       source,
		Reason:       "Power Without Equal",
		Cards:        candidates,
		Permission:   &perm,
		Keyword:      game.MayCastKeywordHandCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Don't cast a spell",
		Then:         then,
		Carry:        candidates,
	})
}

// powerWithoutEqualNext are the continuations after the first and second
// casts: a spell cast offers the next one. On-disk keys: never renamed,
// never reused.
var powerWithoutEqualNext []game.ChooseCardsThen
