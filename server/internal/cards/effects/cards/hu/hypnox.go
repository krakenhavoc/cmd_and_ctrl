package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hypnox — Creature — Nightmare Horror {8}{B}{B}{B}, 8/8 (Torment, S82 gap d003,
// #5612):
//
//	"Flying
//	 When this creature enters, if you cast it from your hand, exile all cards from
//	 target opponent's hand.
//	 When this creature leaves the battlefield, return the exiled cards to their
//	 owner's hand."
//
// Angel of the Dire Hour's intervening "if you cast it from your hand", with the
// target opponent's whole hand exiled and linked to this object (CR 607.2a), and
// Wormfang Behemoth's leaves trigger returning every card still linked.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b850015f-527f-4e5a-87a6-46a0814bdb70",
		Name:            "Hypnox",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.On(game.EventETB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
					return effects.B06SelfETB(ev, source, lki, g) && effects.B30CastFromHand(g, source.InstanceID)
				}, "Hypnox — exile all cards from target opponent's hand", effects.S82OldD003HypnoxExile),
				effects.TargetPlayer("target opponent", effects.Opponent())),
			effects.S82OldB627ReturnLinkedExiledCardsToHand("Hypnox — return the exiled cards to their owner's hand"),
		},
	})
}
