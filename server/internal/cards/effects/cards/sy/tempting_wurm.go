package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tempting Wurm — Creature — Wurm {1}{G}, 5/5 (Onslaught, S82, #5610):
//
//	"When this creature enters, each opponent may put any number of artifact,
//	 creature, enchantment, and/or land cards from their hand onto the
//	 battlefield."
//
// Iwamori of the Open Fist's put-from-hand for every opponent in turn, each
// choosing for themselves, "any number" being up to every matching card in
// that opponent's hand (the put is one batch, so every entry sees the board as
// it stood before any of them arrived). The cards enter under that opponent's
// control; an opponent with none to put is not asked.
//
// No simplification.
func init() {
	const name = "Tempting Wurm"
	effects.Register(effects.Spec{
		OracleID:     "a2976426-108b-43a6-ab04-f71afac79893",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — each opponent may put any number of artifact, creature, enchantment, and/or land cards from their hand onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var opponents []uuid.UUID
					effects.EachOpponent(g, item.Controller, func(opp uuid.UUID) bool {
						opponents = append(opponents, opp)
						return false
					})
					for _, opp := range opponents {
						p := ctx.PlayerByID(opp)
						if p == nil || p.Hand == nil || len(p.Hand.Cards) == 0 {
							continue
						}
						if err := (effects.PutFromHandOntoBattlefield{
							Player:   opp,
							Match:    effects.Or(effects.Artifact(), effects.Creature(), effects.Enchantment(), effects.Land()),
							Optional: true,
							Max:      len(p.Hand.Cards),
							Label:    name + " — you may put any number of artifact, creature, enchantment, and/or land cards from your hand onto the battlefield",
						}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
