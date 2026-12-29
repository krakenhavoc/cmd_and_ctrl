package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ouphe Vandals — Creature — Ouphe Rogue {2}{G}, 2/2 (Fifth Dawn, #5604):
//
//	"{G}, Sacrifice this creature: Counter target activated ability from an
//	 artifact source and destroy that artifact if it's on the battlefield.
//	 (Mana abilities can't be targeted.)"
//
// Brown Ouphe's target clause. The ability's source object is read before it
// is countered; the artifact is destroyed only if that same object is still
// on the battlefield (CR 400.7), so an artifact that was sacrificed to pay
// for the ability is left alone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7bee3848-24e2-4e12-a341-a759214308c0",
		Name:         "Ouphe Vandals",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}, Sacrifice this creature: Counter target activated ability from an artifact source and destroy that artifact if it's on the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{G}"), effects.SacrificeThis()),
			Targets: effects.TargetSpellOrAbility("target activated ability from an artifact source", effects.AnActivatedAbilityItem(), effects.OldB607FromAnArtifactSource()),
			Effect:  oupheVandalsResolve,
		}},
	})
}

func oupheVandalsResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	legal := ctx.LegalTargets()
	if len(legal) == 0 {
		return nil
	}
	ability := g.StackItemForEffect(legal[0].ID)
	if ability == nil {
		return nil
	}
	ref, hasRef := g.SourceObjectForEffect(ability)
	if err := (effects.CounterTarget{StackID: legal[0].ID}).Apply(ctx); err != nil {
		return err
	}
	if !hasRef || !effects.OnBattlefield(g, ref.ID) {
		return nil
	}
	if c, ok := g.LookupCardForEffect(ref.ID); !ok || c.ObjectEpoch != ref.Epoch {
		return nil
	}
	return effects.DestroyTarget{Target: ref.ID}.Apply(ctx)
}
