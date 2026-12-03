package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chomping Mastasaur — Creature — Dinosaur {4}{R}{R}, 6/6 (Alchemy:
// Aetherdrift, S82 GAP7 batch f106, #6479):
//
//	"Whenever this creature enters or attacks, discard a card, then seek a
//	 nonland card. When you discard a card this way, this creature deals
//	 damage equal to the discarded card's mana value to any target."
//
// The discard is the controller's choice. Once it is done the seek
// (seek.go, seam S7-03) runs whether or not a card was discarded (an empty
// hand discards nothing, CR 701.9b, and the seek still happens), and then the
// reflexive trigger (CR 603.12) is created only if a card really was
// discarded: it deals damage equal to that card's mana value, read in the
// graveyard, to the any-target chosen as it goes on the stack. A Mastasaur
// that has left the battlefield by then still deals the damage as it last
// existed (CR 608.2h). A discarded land has mana value 0, so it deals none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "adb34f27-abfd-4323-9b5a-b68166213a46",
		Name:         "Chomping Mastasaur",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("Chomping Mastasaur — discard a card, then seek a nonland card; when you discard a card this way, deal damage equal to its mana value to any target",
				func(g *game.Game, item *game.StackItem) error {
					return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
						Player:   item.Controller,
						Source:   item.SourceCardID,
						N:        1,
						Question: "Chomping Mastasaur — discard a card",
					}, chompingMastasaurDiscarded, nil)
				}),
		},
	})
}

var chompingMastasaurDiscarded = game.RegisterDiscardThen("choose-cards/chomping-mastasaur-discard-then-seek",
	func(g *game.Game, r game.DiscardsDone) error {
		ctx := effects.KeyedContext(g, r.Player, r.Source)
		if err := (effects.Seek{N: 1, Match: effects.SeekNonland}).Apply(ctx); err != nil {
			return err
		}
		cards := r.Discarded.Cards()
		if len(cards) == 0 {
			return nil
		}
		discarded, ok := g.LookupCardForEffect(cards[0])
		if !ok {
			return nil
		}
		return effects.ReflexiveTrigger{
			Label:  "Chomping Mastasaur — deal damage equal to the discarded card's mana value to any target",
			Body:   chompingMastasaurDamageBody,
			Params: game.EffectParams{Amount: discarded.ManaValue()},
		}.Apply(ctx)
	})

var chompingMastasaurDamageBody = game.ReflexiveBody("chomping-mastasaur/damage", chompingMastasaurDamage,
	effects.ConstTargets(func() *game.TargetSpec { return effects.Harmful(effects.TargetAny()) }))

func chompingMastasaurDamage(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	ctx := effects.NewContext(g, item)
	if p.Amount <= 0 {
		return nil
	}
	for _, t := range ctx.LegalTargets() {
		return effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: p.Amount}.Apply(ctx)
	}
	return nil
}
