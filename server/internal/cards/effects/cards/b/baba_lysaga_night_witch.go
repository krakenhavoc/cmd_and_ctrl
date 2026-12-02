package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Baba Lysaga, Night Witch — Legendary Creature — Human Warlock {1}{B}{G},
// 3/3 (Commander Legends, S82 gap batch d128, #5490):
//
//	"{T}, Sacrifice up to three permanents: If there were three or more card
//	 types among the sacrificed permanents, each opponent loses 3 life, you
//	 gain 3 life, and you draw three cards."
//
// The cost is #6121's SacrificeUpTo beside the {T}: the activator names any
// number from zero to three, and the effect reads what was paid back off the
// stack item (ctx.SacrificedPermanents), each permanent as it last existed on
// the battlefield (CR 608.2h), so an artifact creature counts as both types.
// "Card types" are the card types alone (CR 205.2a); the permanents' subtypes
// and supertypes are not counted.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d6cd4aa1-ff3a-4453-8735-e5ace5cbe386",
		Name:         "Baba Lysaga, Night Witch",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Purpose: game.Purpose{Draws: 3, Answers: game.AnswerSacOutlet},
			Label:   "{T}, Sacrifice up to three permanents: If there were three or more card types among the sacrificed permanents, each opponent loses 3 life, you gain 3 life, and you draw three cards.",
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeUpTo(3, "up to three permanents", effects.Permanent())),
			Effect:  babaLysagaResolve,
		}},
	})
}

// babaLysagaResolve is the effect: three distinct card types among the
// sacrificed permanents, then the drain and the draw.
func babaLysagaResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	types := map[string]bool{}
	for _, p := range ctx.SacrificedPermanents() {
		for _, ty := range p.Characteristic.Types {
			types[ty] = true
		}
	}
	if len(types) < 3 {
		return nil
	}
	if err := (effects.EachOpponentLosesLife{N: 3}).Apply(ctx); err != nil {
		return err
	}
	if err := (effects.GainLife{Amount: 3}).Apply(ctx); err != nil {
		return err
	}
	return effects.DrawCards{N: 3}.Apply(ctx)
}
