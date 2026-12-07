package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Queen of Wolves — {3}{R}{G} Legendary Creature — Wolf Noble 5/5
// (Unknown Event, GAP8 batch g012, #6479):
//
//	"Other Wolves and Werewolves you control get +1/+1.
//	 Whenever The Queen of Wolves attacks, create a tapped and attacking
//	 token that's a copy of a random Wolf creature card
//	 Partner—King and Queen"
//
// The anthem is the tribal lord. The attack trigger draws one catalog Wolf
// creature card on the keyed pick stream (seam S8-03; the owner's Q2 a makes
// the C2 catalog the pool) and makes a token copy of it (CR 707.2) tapped and
// attacking: its controller chooses what it attacks (CR 508.4), the Queen's
// defender offered first. It was never declared as an attacker, so it fires
// no attack trigger. "Partner—King and Queen" is the CR 702.124i
// partner-with-text pairing the deck checker reads off the oracle text
// (deck/partner.go); in play it does nothing. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "690ea8d5-679e-4367-92ed-2a331cf1ce02",
		Name:         "The Queen of Wolves",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Wolf", "Werewolf"}, Others: true, YoursOnly: true}, 1, 1),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("The Queen of Wolves — create a tapped and attacking token that's a copy of a random Wolf creature card",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.RandomCatalogTemplate(ctx, game.CatalogCardFilter{CardType: "creature", Subtype: ctx.TextSubtype("Wolf")})
					if !ok {
						return nil
					}
					return effects.CreateTappedAttackingTokenCopyOf(ctx, t, "The Queen of Wolves")
				}),
		},
	})
}
