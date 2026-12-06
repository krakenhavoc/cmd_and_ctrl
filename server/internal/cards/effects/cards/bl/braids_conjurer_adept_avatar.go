package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Braids, Conjurer Adept Avatar — Vanguard (MTGO Vanguard, hand +0, life +3):
//
//	"{2}: Each player may put a land card from their hand onto the
//	 battlefield tapped.
//	 {3}: Each player may put a noncreature artifact card from their hand
//	 onto the battlefield.
//	 {4}: Each player may put a creature card from their hand onto the
//	 battlefield. Activate only as a sorcery."
//
// Three activated abilities of a vanguard, from its owner's command zone
// (CR 902.7, ADR 0232). Each player is asked in turn order from the active
// player (CR 101.4); a player with no matching card is not asked. No
// simplification.
func init() {
	each := func(label string, match effects.CardPredicate, tapped bool) func(g *game.Game, item *game.StackItem) error {
		return func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			for _, id := range effects.GapB34TableInTurnOrder(ctx) {
				if err := (effects.PutFromHandOntoBattlefield{
					Player:   id,
					Match:    match,
					Tapped:   tapped,
					Optional: true,
					Label:    "Braids, Conjurer Adept Avatar — you may put " + label + " from your hand onto the battlefield",
				}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "f8a02f35-7846-40bc-960e-11198b314fb8",
		Name:         "Braids, Conjurer Adept Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{2}: Each player may put a land card from their hand onto the battlefield tapped.",
				Zones:   effects.VanguardZone,
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.ManaCost("{2}"),
				Effect:  each("a land card", effects.Land(), true),
			},
			{
				Label:   "{3}: Each player may put a noncreature artifact card from their hand onto the battlefield.",
				Zones:   effects.VanguardZone,
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.ManaCost("{3}"),
				Effect:  each("a noncreature artifact card", effects.And(effects.Artifact(), effects.Noncreature()), false),
			},
			{
				Label:        "{4}: Each player may put a creature card from their hand onto the battlefield. Activate only as a sorcery.",
				Zones:        effects.VanguardZone,
				Cost:         effects.ManaCost("{4}"),
				SorcerySpeed: true,
				Effect:       each("a creature card", effects.Creature(), false),
			},
		},
	})
}
