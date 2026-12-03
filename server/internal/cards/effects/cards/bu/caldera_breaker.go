package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Caldera Breaker — Artifact Creature — Golem {3}{R}{R}{R}, 6/6 (Alchemy):
//
//	"Trample
//	 When Caldera Breaker enters, exile all Mountain cards from your
//	 library. When you do, Caldera Breaker deals that much damage to
//	 target creature or planeswalker an opponent controls.
//	 When Caldera Breaker dies, put all cards exiled with it onto the
//	 battlefield under their owner's control. Conjure four cards named
//	 Volcanic Geyser into your library, then shuffle."
//
// The exile is linked to the Breaker (CR 607.2a). "When you do" is a
// reflexive trigger (CR 603.12) put on the stack only if at least one card
// was exiled, carrying the count as the damage; its target is chosen as it
// goes on the stack. The death trigger returns every linked card still in
// exile together, as Savior of Ollenbock does, then conjures four real
// Volcanic Geysers into the library and shuffles it (ADR 0099 amendment
// 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "17dac131-8bf0-4851-bc98-15948e37276f",
		Name:            "Caldera Breaker",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Caldera Breaker — exile all Mountain cards from your library; when you do, it deals that much damage to target creature or planeswalker an opponent controls", calderaExile),
			effects.WhenThisDies("Caldera Breaker — put all cards exiled with it onto the battlefield under their owners' control; conjure four cards named Volcanic Geyser into your library, then shuffle",
				func(g *game.Game, item *game.StackItem) error {
					if err := effects.ReturnAllExiledWithThisTogether(g, item); err != nil {
						return err
					}
					return calderaConjure.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var calderaConjure = effects.CheckConjure("Caldera Breaker", effects.Conjure{
	Names:   []string{"Volcanic Geyser", "Volcanic Geyser", "Volcanic Geyser", "Volcanic Geyser"},
	Zone:    game.ZoneLibrary,
	Shuffle: true,
})

// calderaStrikeBody is the reflexive trigger: that much damage to target
// creature or planeswalker an opponent controls. A registered body.
var calderaStrikeBody = game.ReflexiveBody("caldera-breaker/strike", effects.BreechesBlastEffect,
	func(_ uuid.UUID, _ game.EffectParams) *game.TargetSpec {
		return effects.TargetPermanent("target creature or planeswalker an opponent controls", effects.Or(effects.Creature(), effects.Planeswalker()), effects.OpponentControls())
	})

func calderaExile(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	p := g.PlayerByIDForEffect(ctx.Controller())
	if p == nil || p.Library == nil {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Library.Cards {
		if c.HasSubtypeWord("Mountain") {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return g.ExileLinkedKeyedForEffect(ref, ids, ctx.ItemTail(calderaExiled))
}

// calderaExiled is "When you do": told the cards that reached exile, it puts
// the reflexive trigger on the stack with that many as the damage, and only
// if at least one did. An on-disk key.
var calderaExiled = effects.CardTail("tail/gap7-f033-caldera-breaker-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	t := effects.WhenYouDo("Caldera Breaker — it deals that much damage to target creature or planeswalker an opponent controls", calderaStrikeBody)
	t.Params = game.EffectParams{Amount: len(o.IDs)}
	return t.Apply(ctx)
})
