package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Drekavac — Creature — Beast {1}{B}, 3/3 (Dissension, S82 OLD gap d070, #5598):
//
//	"When this creature enters, sacrifice it unless you discard a noncreature
//	 card."
//
// Body Snatcher's shape with the set rule "a noncreature card": a discard
// prompt that may be declined, and a keyed rule that refuses a creature card.
// With no noncreature card in hand the sacrifice is immediate. The sacrifice
// only happens to the same object (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f7971f22-2689-4c6f-9fea-1afc4f5afed3",
		Name:         "Drekavac",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Drekavac — sacrifice it unless you discard a noncreature card", drekavacEnters),
		},
	})
}

func drekavacEnters(g *game.Game, item *game.StackItem) error {
	if !effects.SourceIsStillThisPermanent(g, item) {
		return nil
	}
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Eliminated {
		return nil
	}
	hasNoncreature := false
	if p.Hand != nil {
		for _, c := range p.Hand.Cards {
			if !c.IsCreature() {
				hasNoncreature = true
			}
		}
	}
	if !hasNoncreature {
		return effects.SacrificePermanent{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
	}
	return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player:   item.Controller,
		Source:   item.SourceCardID,
		N:        1,
		UpTo:     true,
		Question: "Drekavac — discard a noncreature card, or sacrifice it?",
		Asked:    game.NewAskedItem(item),
	}, drekavacDiscarded, nil)
}

// drekavacDiscarded is the discard answered: a pick of a creature card is
// refused, and no pick at all is the decline, which sacrifices the Drekavac if
// it is still the same object. An on-disk key: never renamed, never reused.
var drekavacDiscarded = game.RegisterDiscardThenRule("choose-cards/drekavac-discard",
	func(picked []game.Card) bool { return len(picked) == 1 && !picked[0].IsCreature() },
	func(g *game.Game, r game.DiscardsDone) error {
		if r.Item == nil || len(r.Discarded.Cards()) > 0 {
			return nil
		}
		if !effects.SourceIsStillThisPermanent(g, r.Item) {
			return nil
		}
		return effects.SacrificePermanent{Target: r.Item.SourceCardID}.Apply(effects.NewContext(g, r.Item))
	})
