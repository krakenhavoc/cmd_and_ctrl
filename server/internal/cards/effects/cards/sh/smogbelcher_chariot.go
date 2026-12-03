package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Smogbelcher Chariot — Artifact — Vehicle {2}{B}, 3/3 (Alchemy: Dominaria
// United, S82 GAP7 f120, #6479):
//
//	"Menace, deathtouch, lifelink
//	 Whenever Smogbelcher Chariot attacks, target creature that crewed it this
//	 turn perpetually gains your choice of menace, deathtouch, or lifelink.
//	 Crew 3"
//
// The target is a creature still on the battlefield that paid to crew this
// Vehicle (this object, CR 400.7) this turn; its card gets the keyword you
// choose as the trigger resolves, in every zone from then on (S7-04).
//
// No simplification.
var smogbelcherChariotKeyword = effects.OptionPickThen("option-pick/gap7-f120-smogbelcher-chariot-keyword",
	func(ctx *effects.Context, r game.OptionPicked) error {
		if r.Option == nil || len(r.Carry) == 0 {
			return nil
		}
		return ctx.Game.GainKeywordPerpetuallyForEffect(r.Carry[0], r.Option.Label)
	})

func init() {
	effects.Register(effects.Spec{
		OracleID:        "0d078613-354a-4252-b42d-fdf0d1964065",
		Name:            "Smogbelcher Chariot",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace", "deathtouch", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WheneverThisAttacks("Smogbelcher Chariot — target creature that crewed it this turn perpetually gains your choice of menace, deathtouch, or lifelink",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						t, ok := ctx.ClauseTarget(0)
						if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
							return nil
						}
						return effects.PickOption{
							Question: "Smogbelcher Chariot — the creature perpetually gains menace, deathtouch or lifelink",
							Options:  []game.ChoiceOption{{Label: "menace"}, {Label: "deathtouch"}, {Label: "lifelink"}},
							ThenKey:  smogbelcherChariotKeyword,
							Carry:    []uuid.UUID{t.ID},
						}.Apply(ctx)
					}),
				effects.CrewedThis(effects.TargetCreature("target creature that crewed it this turn"))),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 3",
			Cost:    effects.CrewCost(3),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("Smogbelcher Chariot"),
		}},
	})
}
