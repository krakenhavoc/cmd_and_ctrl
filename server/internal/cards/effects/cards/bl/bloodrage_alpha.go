package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bloodrage Alpha — Creature — Wolf {3}{R}, 4/4 (Alchemy: Innistrad, S82
// GAP9 h026, seam S9-15, #6479):
//
//	"When this creature enters, choose one —
//	 • Another target Wolf or Werewolf you control fights target creature
//	   you don't control.
//	 • You get a one-time boon with "When you cast a Wolf or Werewolf spell,
//	   it gains 'When this creature enters, it fights up to one target
//	   creature you don't control.'""
//
// A modal enters trigger (CR 603.3c): the mode and the first bullet's two
// targets are chosen as it goes on the stack, and the fight happens only
// while both are still legal (CR 701.14, 608.2b). The boon is an
// EmblemSpec{Boon: true} with one cast trigger, gone as it triggers. Its
// "it gains '…'" is the catalog ability bundle below (ADR 0093) granted to
// the Wolf or Werewolf spell on the stack, pinned to it and carried to the
// permanent it becomes (CR 400.7a; game.GrantAbilitiesToPermanentSpellForEffect),
// so the granted enters trigger is that creature's own: it triggers as the
// creature enters, its "up to one" target is chosen then, and the creature
// fights it. A spell that left the stack before the boon's trigger resolved
// gains nothing (CR 400.7).
//
// No simplification.
const bloodrageAlphaFightGrant = "bloodrage-alpha/enters-fights-up-to-one"

func init() {
	wolfOrWerewolf := effects.Or(effects.OfCreatureType("Wolf"), effects.OfCreatureType("Werewolf"))
	effects.Register(effects.Spec{
		OracleID:     "fde9e060-68ae-469f-9ab4-25fccac78568",
		Name:         "Bloodrage Alpha",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: bloodrageAlphaFightGrant,
			Triggered: []game.TriggeredAbility{
				effects.Targeting(effects.WhenThisEnters("When this creature enters, it fights up to one target creature you don't control.",
					effects.Do(effects.Instruction(bloodrageAlphaGrantedFight))),
					effects.TargetCreature("up to one target creature you don't control", effects.Not(effects.YouControl())).WithCount(0, 1)),
			},
			Text: "When this creature enters, it fights up to one target creature you don't control.",
		}},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventETB},
			AppliesTo: effects.B06SelfETB,
			Key:       "Bloodrage Alpha — choose one",
			Effect:    func(*game.Game, *game.StackItem) error { return nil },
			Modes: effects.ChooseOne(
				effects.ModeDoing("Another target Wolf or Werewolf you control fights target creature you don't control.",
					effects.Clauses(
						effects.Another(effects.TargetCreature("another target Wolf or Werewolf you control", effects.YouControl(), wolfOrWerewolf)),
						effects.TargetCreature("target creature you don't control", effects.Not(effects.YouControl())),
					),
					effects.FightTheModesTargets),
				effects.ModeDoing("You get a one-time boon with \"When you cast a Wolf or Werewolf spell, it gains 'When this creature enters, it fights up to one target creature you don't control.'\"",
					nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error { return effects.CreateEmblem{}.Apply(ctx) }),
			),
		}},
		Emblem: &effects.EmblemSpec{
			Label: "Bloodrage Alpha boon",
			Text:  "When you cast a Wolf or Werewolf spell, it gains \"When this creature enters, it fights up to one target creature you don't control.\"",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.On(game.EventCast, effects.YouCast(wolfOrWerewolf),
					"Bloodrage Alpha boon — that spell gains \"When this creature enters, it fights up to one target creature you don't control.\"",
					effects.ThatPermanentSpellGainsBundle(bloodrageAlphaFightGrant)),
			},
		},
	})
}

// bloodrageAlphaGrantedFight is the granted trigger: this creature fights
// the target, if it chose one and both are still there (CR 701.14b).
func bloodrageAlphaGrantedFight(ctx *effects.Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			return effects.B10Fight(ctx, ctx.Source(), t.ID)
		}
	}
	return nil
}
