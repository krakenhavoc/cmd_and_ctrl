package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Zacama, Primal Calamity — Legendary Creature — Elder Dinosaur
// {6}{R}{G}{W}, 9/9 (EDHREC rank 1797):
//
//	"Reach, vigilance, trample
//	 When Zacama enters, if you cast it, untap all lands you control.
//	 {2}{R}: Zacama deals 3 damage to target creature.
//	 {2}{G}: Destroy target artifact or enchantment.
//	 {2}{W}: You gain 3 life."
//
// The nine-mana Naya commander that pays for itself. Three keywords
// on PrintedKeywords; three ordinary activated abilities, each one
// primitive with its own target clause; and an ETB whose intervening
// "if you cast it" is read off the event log (b16EnteredFromStack —
// the zone move that preceded the ETB came from the stack), so a
// reanimated or flickered Zacama untaps nothing, as printed. The
// untap is every tapped land the controller controls.
//
// Intervening-if caveat, shared with every such card in the catalog:
// the condition is checked when the trigger is put on the stack and
// not again on resolution, which for "if you cast it" can never
// change between the two.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "23270e4a-a222-4ffb-a946-d0e20d665187",
		Name:            "Zacama, Primal Calamity",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach", "vigilance", "trample"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersIf(func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B16EnteredFromStack(g, source.InstanceID)
			}, "Zacama, Primal Calamity — untap all lands you control", func(g *game.Game, item *game.StackItem) error {
				return effects.B16UntapAllYouControlMatching(effects.NewContext(g, item), item.Controller, func(c game.Card) bool { return c.IsLand() })
			}),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{2}{R}: Zacama deals 3 damage to target creature.",
				Cost:    effects.ManaCost("{2}{R}"),
				Targets: effects.TargetCreature("target creature"),
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 3)),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.DealDamage{Source: item.SourceCardID, Target: id, Amount: 3}.Apply(ctx)
				},
			},
			{
				Label:   "{2}{G}: Destroy target artifact or enchantment.",
				Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
				Cost:    effects.ManaCost("{2}{G}"),
				Targets: effects.TargetPermanent("target artifact or enchantment", effects.Or(effects.Artifact(), effects.Enchantment())),
				Effect:  effects.DestroyFirstLegalTarget,
			},
			{
				Label:   "{2}{W}: You gain 3 life.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.ManaCost("{2}{W}"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.GainLife{Player: item.Controller, Amount: 3}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}
