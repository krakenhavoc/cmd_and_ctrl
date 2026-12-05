package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// I Am Duskmourn — Ongoing Scheme (Duskmourn Commander, GAP7 batch f215,
// seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 At the beginning of your end step, you may cast a spell from your hand
//	 without paying its mana cost. If you do, abandon this scheme."
//
// The cast is made during the trigger's resolution (CR 608.2g) through the
// free hand-cast offer, Kellan, the Kid's shape: a pass-closed {0}
// permission over the hand's cards with a spell face (a land is never
// offered). The rest of the resolution runs once the offer is answered,
// told what was cast: a spell cast abandons the scheme (CR 701.33);
// declining, or a hand with no spell, leaves it face up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "09570ff4-32d9-4a60-97d7-883726ad7c14",
		Name:         "I Am Duskmourn",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("I Am Duskmourn — you may cast a spell from your hand without paying its mana cost; if you do, abandon this scheme",
				iAmDuskmournOffer),
		},
	})
}

func iAmDuskmournOffer(g *game.Game, item *game.StackItem) error {
	you, source := item.Controller, item.SourceCardID
	perm := effects.AnySpell.On(g.FreeCastFromHandPermission(you, source, "I Am Duskmourn"))
	candidates := effects.FreeCastCandidates(g, &perm, effects.AllHandCardIDs(g, you))
	if len(candidates) == 0 {
		return nil
	}
	if !g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      you,
		Source:       source,
		Reason:       "I Am Duskmourn",
		Cards:        candidates,
		Permission:   &perm,
		Keyword:      game.MayCastKeywordHandCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Don't cast a spell",
		Then:         iAmDuskmournAfterTheCast,
		Carry:        candidates,
	}) {
		g.RunResolutionCastThenForEffect(iAmDuskmournAfterTheCast, you, source, nil)
	}
	return nil
}

// iAmDuskmournAfterTheCast is "If you do, abandon this scheme": it runs
// once the cast prompt is answered, told the cards that were cast as
// Picked. An on-disk key: never renamed, never reused.
var iAmDuskmournAfterTheCast = effects.AskedPick("choose-cards/i-am-duskmourn-if-you-do", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	ctx.Game.AbandonSchemeForEffect(ctx.Source())
	return nil
})
