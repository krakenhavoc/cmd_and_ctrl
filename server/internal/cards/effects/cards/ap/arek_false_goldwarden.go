package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arek, False Goldwarden — Legendary Creature — Human Cleric {W}{B}, 2/2
// (Alchemy: Phyrexia: All Will Be One; S82 GAP7 batch f189, #6479):
//
//	"Starting intensity 0
//	 Whenever another creature you control enters, cards you own named
//	 Arek, False Goldwarden intensify by 1.
//	 {3}{W}{B}, {T}, Sacrifice Arek, False Goldwarden: Target opponent
//	 loses X life and you gain X life, where X is Arek's intensity."
//
// Intensity is seam S7-14 (game/intensity.go). The sacrifice is a cost,
// so X is read off the card in the graveyard as the ability resolves: an
// intensity is the card's.
//
// No simplification.
func init() {
	const name = "Arek, False Goldwarden"
	effects.Register(effects.Spec{
		OracleID:          "ea1130c0-0bf1-47e6-a475-c5eaeddbbba1",
		Name:              name,
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(0),
		Triggered: []game.TriggeredAbility{
			effects.WheneverAnotherCreatureEntersUnderYourControl(name+" — cards you own named Arek, False Goldwarden intensify by 1",
				effects.Do(effects.IntensifyOwnedNamed{Name: name, N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{W}{B}, {T}, Sacrifice Arek, False Goldwarden: Target opponent loses X life and you gain X life, where X is Arek's intensity.",
			Cost:    effects.Plus(effects.ManaCost("{3}{W}{B}"), effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				victim := effects.TargetedPlayer(ctx)
				if victim == uuid.Nil {
					return nil
				}
				x := effects.SourceIntensity(ctx)
				if x <= 0 {
					return nil
				}
				if err := g.ChangePlayerLifeForEffect(item.SourceCardID, victim, -x); err != nil {
					return err
				}
				return effects.GainLife{Player: item.Controller, Amount: x}.Apply(ctx)
			},
		}},
	})
}
