package cardsth

import (
	"errors"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Moonbase — Plane — Moon (Doctor Who, S82 #5473):
//
//	"Low Gravity — All creatures have "{2}: This creature gains flying
//	 until end of turn. Activate only as a sorcery."
//	 Whenever chaos ensues, for each opponent, choose up to one target
//	 creature card in that player's graveyard. Put those cards onto the
//	 battlefield face down under your control. They're 2/2 Cyberman
//	 artifact creatures."
//
// A plane (ADR 0216 §6). Low Gravity is Besieged Viking Village's shape: a
// layer-6 grant to every creature, the activator being whoever controls the
// creature. The chaos ability is Tasha's per-opponent target clauses over
// graveyards (PerOpponentGraveyardClauses) and Missy's face-down return as
// the 2/2 nameless Cyberman artifact creature (CR 708.2); the cards come
// back untapped and under the planar controller's control.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "381f510b-8696-4af1-a6c9-d1175e9f36d0",
		Name:         "The Moonbase",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: theMoonbaseLowGravity,
			Activated: []effects.ActivatedAbility{{
				Label:        "{2}: This creature gains flying until end of turn. Activate only as a sorcery.",
				Cost:         effects.ManaCost("{2}"),
				SorcerySpeed: true,
				Effect:       effects.ThisGainsKeywordUntilEndOfTurn("flying", "The Moonbase — flying until end of turn"),
			}},
			Text: "{2}: This creature gains flying until end of turn. Activate only as a sorcery.",
		}},
		Static: []game.StaticAbility{effects.GrantAbilities(theMoonbaseAllCreatures, theMoonbaseLowGravity)},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverChaosEnsues("The Moonbase — for each opponent, put up to one target creature card from their graveyard onto the battlefield face down under your control as a 2/2 Cyberman artifact creature",
				theMoonbaseChaos),
				effects.PerOpponentGraveyardClauses("creature card", effects.Creature())),
		},
	})
}

const theMoonbaseLowGravity = "the-moonbase/low-gravity"

func theMoonbaseAllCreatures(target *game.Card, _ *game.Game, _ *game.Card) bool {
	return target.IsCreature()
}

func theMoonbaseChaos(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if _, err := g.ReturnFromGraveyardFaceDownForEffect(t.ID, item.Controller, false, effects.CybermanBody()); err != nil && !errors.Is(err, game.ErrCardNotFound) {
			return err
		}
	}
	return nil
}
