package cardssh

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skybreen — Plane — Kaldheim (Planechase Anthology, S82 gap8 g053, S8-32):
//
//	"Players play with the top card of their libraries revealed.
//	 Spells that share a card type with the top card of a library can't
//	 be cast.
//	 Whenever chaos ensues, target player loses life equal to the number
//	 of cards in their hand."
//
// A plane (ADR 0216 §6); its statics work from the command zone while it
// is face up (CR 901.7). The reveal is Wizened Snitches' every-library
// clause (game.LibraryTopRevealedEachPlayer), which the library-top read
// takes from a face-up plane too. The ban is a cast restriction on every
// player: a spell whose card types (CR 205.2a) meet those of the top card
// of any player's library is refused at announcement. The chaos ability
// (CR 311.7) counts the target's hand as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "61006acf-de38-420b-ab7a-685fbd64141c",
		Name:              "Skybreen",
		Completeness:      effects.CompletenessFull,
		LibraryTopVisible: game.LibraryTopRevealedEachPlayer,
		CastRestrictions: []game.CastRestriction{{
			Label:   "Skybreen — spells that share a card type with the top card of a library can't be cast",
			Forbids: skybreenForbids,
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("Skybreen — target player loses life equal to the number of cards in their hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind != game.TargetPlayer {
							continue
						}
						p := g.PlayerByIDForEffect(t.ID)
						if p == nil || p.Hand == nil || len(p.Hand.Cards) == 0 {
							return nil
						}
						return g.ChangePlayerLifeForEffect(ctx.Source(), t.ID, -len(p.Hand.Cards))
					}
					return nil
				}),
				effects.TargetPlayer("target player")),
		},
	})
}

// skybreenForbids refuses a spell that shares a card type with the top
// card of any library at the table.
func skybreenForbids(q game.CastQuery) bool {
	spell := game.CardTypesOf(q.Card)
	if len(spell) == 0 {
		return false
	}
	for _, p := range q.Game.Seats {
		if p == nil || p.Eliminated || p.Library == nil || len(p.Library.Cards) == 0 {
			continue
		}
		top, err := p.Library.Top()
		if err != nil {
			continue
		}
		for _, a := range game.CardTypesOf(top) {
			for _, b := range spell {
				if strings.EqualFold(a, b) {
					return true
				}
			}
		}
	}
	return false
}
