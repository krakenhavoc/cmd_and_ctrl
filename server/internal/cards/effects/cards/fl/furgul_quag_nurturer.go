package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Furgul, Quag Nurturer — Legendary Creature — Elf Shaman {2}{B}{G}, 2/4
// (Alchemy):
//
//	"At the beginning of your end step, conjure a card named Slimy Dualleech
//	 onto the battlefield if you control no Leeches. Otherwise, put a +1/+1
//	 counter on each Leech you control.
//	 {T}, Sacrifice a creature: Add an amount of {G} equal to the sacrificed
//	 creature's power."
//
// The "if you control no Leeches" is part of the effect, read as it resolves,
// not an intervening if. The ability is a mana ability (CR 605.1a): its cost
// pays the sacrifice, and the mana is the sacrificed creature's power as it
// last existed (CR 608.2h), read off the paid-cost record. Slimy Dualleech is
// a real conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bf9355a8-6700-4e9a-bb32-593ca7036dd4",
		Name:         "Furgul, Quag Nurturer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Furgul, Quag Nurturer — conjure a card named Slimy Dualleech onto the battlefield if you control no Leeches; otherwise put a +1/+1 counter on each Leech you control",
				furgulEndStep),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{
				Tap:            true,
				SacrificeOther: effects.SacrificeACreature().SacrificeOther,
			},
			ProducedForPaid: func(g *game.Game, _, _ uuid.UUID, paid game.PaidCost) game.ManaOutput {
				n := 0
				for _, ref := range paid.SacrificedObjects {
					if info, ok := g.PermanentForEffect(ref); ok && info.Power > 0 {
						n += info.Power
					}
				}
				return game.ManaOutput{Amount: game.ManaAmount{Options: []string{"G"}, N: n}}
			},
			Label:   "{T}, Sacrifice a creature: Add an amount of {G} equal to the sacrificed creature's power.",
			Answers: game.AnswerSacOutlet,
		}},
	})
}

var furgulConjure = effects.CheckConjure("Furgul, Quag Nurturer",
	effects.Conjure{Names: []string{"Slimy Dualleech"}, Zone: game.ZoneBattlefield})

func furgulEndStep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var leeches []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.HasSubtypeWord("Leech") {
			leeches = append(leeches, c.InstanceID)
		}
	}
	if len(leeches) == 0 {
		return furgulConjure.Apply(ctx)
	}
	for _, id := range leeches {
		if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}
